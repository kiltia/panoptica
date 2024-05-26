package cache

import (
	"crawler/internal/cache/storage/clients/mongoclient"
	"crawler/internal/cache/storage/stype"
	"crawler/internal/config"
	"crawler/internal/state"

	log "github.com/sirupsen/logrus"
)

func Startup() {
	if !config.AppConfig.Crawler.Cache.Use {
		log.Infoln("Crawler configured to not use cache")
		state.AppState.CacheClient = nil
		return
	}

	log.WithField(
		"storage",
		config.AppConfig.Crawler.Cache.Storage.String(),
	).Infoln("Initializing cache storage")
	if config.AppConfig.Crawler.Cache.Storage == stype.Mongodb {
		state.AppState.CacheClient = mongoclient.New()
	}

	// TODO(evgenymng): Open real connection
	// state.AppState.CacheClient.Open()

	log.Infoln("Cache storage initialization done")
}

func Shutdown() {
	if !config.AppConfig.Crawler.Cache.Use {
		return
	}

	log.Infoln("Cache storage shutdown")
	// TODO(evgenymng): Close real connection
	// state.AppState.CacheClient.Close()
}
