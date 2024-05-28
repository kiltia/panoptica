package crawler

import (
	"crawler/internal/config"
	"crawler/internal/crawler/client"
	"crawler/internal/state"

	"go.uber.org/zap"
)

func Startup() {
	zap.S().Debug("Initializing Crawler")
	state.AppState.Crawler = client.CrawlerClient{}
	state.AppState.Crawler.InitHttpSession()

	if config.AppConfig.Crawler.Headless {
		if err := state.AppState.Crawler.InitBrowser(); err != nil {
			zap.S().Fatalw("Error in browser initialization", "err", err)
		}
	}

	zap.S().Debug("Crawler initialization complete")
}

func Shutdown() {
	zap.S().Debug("Shutting down Crawler")
	if err := state.AppState.Crawler.Close(); err != nil {
		zap.S().
			Error("Failed to close the browser, trying to continue anyway", "err", err)
	}
	zap.S().Debug("Crawler shutdown complete")
}
