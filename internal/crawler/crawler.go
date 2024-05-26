package crawler

import (
	"crawler/internal/config"
	"crawler/internal/crawler/client"
	"crawler/internal/state"

	log "github.com/sirupsen/logrus"
)

func Startup() {
	log.Debugln("Initializing Crawler")
	state.AppState.Crawler = client.CrawlerClient{}
	state.AppState.Crawler.InitHttpSession()

	if config.AppConfig.Crawler.Headless {
		err := state.AppState.Crawler.InitBrowser()
		if err != nil {
			log.WithError(err).Fatalln("Error in browser initialization")
		}
	}

	log.Debugln("Crawler initialization complete")
}

func Shutdown() {
	log.Debugln("Shutting down Crawler")
	err := state.AppState.Crawler.Close()
	if err != nil {
		log.WithError(err).
			Errorln("Failed to close the browser, trying to continue anyway")
	}
	log.Debugln("Crawler shutdown complete")
}
