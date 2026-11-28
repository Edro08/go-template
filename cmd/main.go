package main

import (
	"context"
	"errors"
	"fmt"
	"go-template/cmd/app"
	"go-template/kit/constants"
	"go-template/kit/utils"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/edro08/go-utils/config"
	"github.com/edro08/go-utils/logger"
)

const (
	tMain = "MAIN"

	envConfigPath     = "CONFIG_PATH"
	defaultConfigPath = "./config.yaml"

	ckServerPort              = "server.port"
	ckServerName              = "server.name"
	ckServerReadHeaderTimeout = "server.readHeaderTimeout"
	ckServerReadTimeout       = "server.readTimeout"
	ckServerWriteTimeout      = "server.writeTimeout"
	ckServerIdleTimeout       = "server.idleTimeout"
	ckServerShutdownTimeout   = "server.shutdown.timeout"

	ckLoggerLevel      = "logger.level"
	ckLoggerFormat     = "logger.format"
	ckLoggerEnableFile = "logger.enableFile"
	ckLoggerFilePath   = "logger.filePath"
	ckLoggerAddSource  = "logger.addSource"
)

type serverContext struct {
	ctx        context.Context
	cancel     context.CancelFunc
	instanceID string
	serveMux   *http.ServeMux
	server     *http.Server
	serverErr  chan error
	wg         *sync.WaitGroup
	cfg        config.IConfig
	logger     logger.ILogger
}

func main() {
	// 1. Start
	// ____________________________________________________________________________________________________
	var sc serverContext
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	appCtx, cancel := context.WithCancel(signalCtx)
	defer cancel()

	sc.instanceID = utils.NewUUID()
	sc.ctx = appCtx
	sc.cancel = cancel

	sc.serveMux = http.NewServeMux()
	sc.wg = &sync.WaitGroup{}

	loadConfigurations(&sc)
	loadLogger(&sc)
	defer func() {
		_ = sc.logger.Close()
	}()

	// 2. Apps
	// ____________________________________________________________________________________________________
	ao := app.Options{
		Ctx:    sc.ctx,
		Server: sc.serveMux,
		Wg:     sc.wg,
		Cfg:    sc.cfg,
		Logger: sc.logger,
	}

	if err := app.Initializer(ao); err != nil {
		sc.logger.Fatal(tMain, constants.LogStatus, constants.LogFailure, constants.LogError, err.Error())
	}

	// 3. Server Run and Stop
	// ____________________________________________________________________________________________________
	serverStart(&sc)
	serverStop(&sc)
}

func loadConfigurations(sc *serverContext) {
	cfg := config.New(config.Options{})
	if err := cfg.LoadFile(resolveConfigPath()); err != nil {
		log.Fatal(tMain, " ", constants.LogStatus, "=", constants.LogFailure, " ", constants.LogError, "=", err.Error(), " ", constants.LogInstanceID, "=", sc.instanceID)
	}

	sc.cfg = cfg
}

func resolveConfigPath() string {
	if path := strings.TrimSpace(os.Getenv(envConfigPath)); path != "" {
		return path
	}
	return defaultConfigPath
}

func loadLogger(sc *serverContext) {
	minLevel, _ := logger.ParseLevel(sc.cfg.GetString(ckLoggerLevel))
	format, _ := logger.ParseFormat(sc.cfg.GetString(ckLoggerFormat))

	l, err := logger.New(logger.Options{
		MinLevel:         minLevel,
		Format:           format,
		EnableFile:       sc.cfg.GetBool(ckLoggerEnableFile),
		FilePath:         sc.cfg.GetString(ckLoggerFilePath),
		AddSource:        sc.cfg.GetBool(ckLoggerAddSource),
		ContextExtractor: extractTraceAttrs,
	})
	if err != nil {
		log.Fatal(tMain, " ", constants.LogStatus, "=", constants.LogFailure, " ", constants.LogError, "=", err.Error(), " ", constants.LogInstanceID, "=", sc.instanceID)
	}
	sc.logger = l.With(constants.LogInstanceID, sc.instanceID)
}

func extractTraceAttrs(ctx context.Context) []slog.Attr {
	if id, ok := ctx.Value(constants.CtxTraceID).(string); ok && id != "" {
		return []slog.Attr{slog.String(constants.LogTraceID, id)}
	}
	return nil
}

func serverStart(sc *serverContext) {
	port := sc.cfg.GetString(ckServerPort)
	serverName := sc.cfg.GetString(ckServerName)
	if _, err := strconv.Atoi(port); err != nil {
		sc.logger.Fatal(tMain, constants.LogStatus, constants.LogFailure, constants.LogError, err.Error())
	}

	sc.server = &http.Server{
		Addr:              ":" + port,
		Handler:           sc.serveMux,
		ReadHeaderTimeout: sc.getDurationWithDefault(ckServerReadHeaderTimeout, 5*time.Second),
		ReadTimeout:       sc.getDurationWithDefault(ckServerReadTimeout, 15*time.Second),
		WriteTimeout:      sc.getDurationWithDefault(ckServerWriteTimeout, 30*time.Second),
		IdleTimeout:       sc.getDurationWithDefault(ckServerIdleTimeout, 60*time.Second),
	}

	sc.serverErr = make(chan error, 1)
	go func() {
		if err := sc.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			sc.serverErr <- err
		}
	}()

	sc.logger.Info(tMain, constants.LogStatus, fmt.Sprintf("Start server %s in port %s", serverName, port))
}

func serverStop(sc *serverContext) {
	select {
	case <-sc.ctx.Done():
		sc.logger.Info(tMain, constants.LogStatus, "termination signal received via context")
	case err := <-sc.serverErr:
		sc.logger.Error(tMain, constants.LogStatus, constants.LogFailure, constants.LogError, err.Error())
	}

	// Notify workers and other components that shutdown has started.
	sc.cancel()

	timeout := sc.getDurationWithDefault(ckServerShutdownTimeout, 30*time.Second)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	allDone := shutdownComponents(sc, shutdownCtx)

	select {
	case <-allDone:
		sc.logger.Info(tMain, constants.LogStatus, "all components shut down cleanly")
	case <-shutdownCtx.Done():
		sc.logger.Warn(tMain, constants.LogStatus, "shutdown limit reached", "timeout", timeout.String())
	}

	sc.logger.Info(tMain, constants.LogStatus, "Application shutdown finished")
}

func shutdownComponents(sc *serverContext, shutdownCtx context.Context) <-chan struct{} {
	allDone := make(chan struct{})
	go func() {
		var internalWg sync.WaitGroup

		internalWg.Add(1)
		go func() {
			defer internalWg.Done()
			sc.server.SetKeepAlivesEnabled(false)
			if err := sc.server.Shutdown(shutdownCtx); err != nil {
				sc.logger.Error(tMain, "http server shutdown error", constants.LogError, err.Error())
				_ = sc.server.Close()
			}
		}()

		internalWg.Add(1)
		go func() {
			defer internalWg.Done()
			sc.wg.Wait()
		}()

		sc.logger.Info(tMain, constants.LogStatus, "waiting for all components to close...")
		internalWg.Wait()
		close(allDone)
	}()

	return allDone
}

func (sc *serverContext) getDurationWithDefault(key string, df time.Duration) time.Duration {
	if val := sc.cfg.GetString(key); val != "" {
		if d, err := time.ParseDuration(val); err == nil {
			return d
		}
	}

	return df
}
