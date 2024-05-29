package fetcher

import (
	"crawler/internal/config"
	"crawler/internal/state"

	"go.uber.org/zap"
)

func Startup() {
	zap.S().Debug("Initializing Fetcher")
	state.AppState.Fetcher.InitHttpSession()

	if config.AppConfig.Fetcher.Headless {
		if err := state.AppState.Fetcher.InitBrowser(); err != nil {
			zap.S().Fatalw("Error in browser initialization", "err", err)
		}
	}

	zap.S().Debug("Fetcher initialization complete")
}

func Shutdown() {
	zap.S().Debug("Shutting down Fetcher")
	if err := state.AppState.Fetcher.Close(); err != nil {
		zap.S().
			Error("Failed to close the browser, trying to continue anyway", "err", err)
	}
	zap.S().Debug("Fetcher shutdown complete")
}
