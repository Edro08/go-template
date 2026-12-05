package app

import (
	"fmt"
	"net/http"
	"strings"

	"go-template/internal/health"
	"go-template/internal/health/checks"
	"go-template/kit/errs"
)

const (
	ckHealthLive    = "server.health.endpoints.live"
	ckHealthReady   = "server.health.endpoints.ready"
	ckHealthStartup = "server.health.endpoints.startup"
)

// Health registers liveness, readiness, and startup probe routes on the HTTP mux.
func Health(ao Options, deps ...checks.Check) (*health.Handler, error) {
	handler := health.NewHandler(ao.Logger, deps...)

	routes := []struct {
		key     string
		handler http.HandlerFunc
	}{
		{key: ckHealthLive, handler: handler.Live},
		{key: ckHealthReady, handler: handler.Ready},
		{key: ckHealthStartup, handler: handler.Startup},
	}

	for _, route := range routes {
		path := ao.Cfg.GetString(route.key)
		if path == "" || !strings.HasPrefix(path, "/") {
			return nil, fmt.Errorf("%w: invalid health endpoint path for %s: %q", errs.ErrMissingValue, route.key, path)
		}

		ao.Server.HandleFunc("GET "+path, route.handler)
	}

	return handler, nil
}
