package cache

import (
	"crawler/internal/cache/storage/clients/mongoclient"
	"crawler/internal/cache/storage/stype"
	"crawler/internal/config"
	"crawler/internal/state"

	"go.uber.org/zap"
)

func Startup() {
	if !config.AppConfig.Crawler.Cache.Use {
		zap.S().Info("Crawler configured to not use cache")
		state.AppState.CacheClient = nil
		return
	}

	zap.S().
		Debugw("Initializing cache storage", "storage", config.AppConfig.Crawler.Cache.Storage.String())
	if config.AppConfig.Crawler.Cache.Storage == stype.Mongodb {
		state.AppState.CacheClient = mongoclient.New()
	}

	// TODO(evgenymng): Open real connection
	// state.AppState.CacheClient.Open()

	zap.S().Debug("Cache storage initialization done")
}

func Shutdown() {
	if !config.AppConfig.Crawler.Cache.Use {
		return
	}

	zap.S().Info("Cache storage shutdown")

	// TODO(evgenymng): Close real connection
	// state.AppState.CacheClient.Close()
}
