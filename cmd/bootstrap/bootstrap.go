package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"go-template/cmd/bootstrap/app"
	"go-template/kit/constants"
	"go-template/kit/utils"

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
	closers    []func() error
}

// Run boots configuration, logging, shared resources, application modules, and the HTTP server.
func Run() {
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

	// Initialize shared pools (DB, REST/SOAP clients, brokers) here and append their Close hooks to sc.closers.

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
		closeResources(&sc)
		sc.logger.Fatal(tMain, constants.LogStatus, constants.LogFailure, constants.LogError, err.Error())
	}

	// 3. Server Run and Stop
	// ____________________________________________________________________________________________________
	serverStart(&sc)
	serverStop(&sc)
}

func closeResources(sc *serverContext) {
	for _, v := range slices.Backward(sc.closers) {
		if err := v(); err != nil && sc.logger != nil {
			sc.logger.Error(tMain, constants.LogStatus, "resource close error", constants.LogError, err.Error())
		}
	}
}

func loadConfigurations(sc *serverContext) {
	path := defaultConfigPath
	if envPath := strings.TrimSpace(os.Getenv(envConfigPath)); envPath != "" {
		path = envPath
	}

	cfg := config.New(config.Options{})
	if err := cfg.LoadFile(path); err != nil {
		log.Fatal(tMain, " ", constants.LogStatus, "=", constants.LogFailure, " ", constants.LogError, "=", err.Error(), " ", constants.LogInstanceID, "=", sc.instanceID)
	}

	sc.cfg = cfg
}

func loadLogger(sc *serverContext) {
	rawLevel := sc.cfg.GetString(ckLoggerLevel)
	minLevel, ok := logger.ParseLevel(rawLevel)
	if !ok && rawLevel != "" {
		log.Printf("%s %s=invalid_logger_level value=%q %s=%s", tMain, constants.LogStatus, rawLevel, constants.LogInstanceID, sc.instanceID)
	}
	rawFormat := sc.cfg.GetString(ckLoggerFormat)
	format, ok := logger.ParseFormat(rawFormat)
	if !ok && rawFormat != "" {
		log.Printf("%s %s=invalid_logger_format value=%q %s=%s", tMain, constants.LogStatus, rawFormat, constants.LogInstanceID, sc.instanceID)
	}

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
	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		closeResources(sc)
		sc.logger.Fatal(tMain, constants.LogStatus, constants.LogFailure, constants.LogError, fmt.Sprintf("invalid server port: %q", port))
	}

	sc.server = &http.Server{
		Addr:              ":" + port,
		Handler:           sc.serveMux,
		ReadHeaderTimeout: sc.cfg.GetDurationOr(ckServerReadHeaderTimeout, 5*time.Second),
		ReadTimeout:       sc.cfg.GetDurationOr(ckServerReadTimeout, 15*time.Second),
		WriteTimeout:      sc.cfg.GetDurationOr(ckServerWriteTimeout, 30*time.Second),
		IdleTimeout:       sc.cfg.GetDurationOr(ckServerIdleTimeout, 60*time.Second),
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

	timeout := sc.cfg.GetDurationOr(ckServerShutdownTimeout, 30*time.Second)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	allDone := shutdownComponents(sc, shutdownCtx)

	select {
	case <-allDone:
		sc.logger.Info(tMain, constants.LogStatus, "all components shut down cleanly")
	case <-shutdownCtx.Done():
		sc.logger.Warn(tMain, constants.LogStatus, "shutdown limit reached", "timeout", timeout.String())
	}

	closeResources(sc)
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
