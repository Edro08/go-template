package app

import (
	"context"
	"net/http"
	"sync"

	"github.com/edro08/go-utils/config"
	"github.com/edro08/go-utils/logger"
)

// Options holds shared infrastructure dependencies injected from bootstrap into application modules.
type Options struct {
	Ctx    context.Context
	Server *http.ServeMux
	Wg     *sync.WaitGroup
	Cfg    config.IConfig
	Logger logger.ILogger
}

// Initializer wires all application modules and marks startup ready only after every module succeeds.
func Initializer(ao Options) error {
	healthHandler, err := Health(ao)
	if err != nil {
		return err
	}

	// Register business modules here before marking startup ready.
	healthHandler.MarkStartupReady()
	return nil
}
