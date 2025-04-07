package scraper

import (
	"context"

	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/state"
	"crawler/pkg/log"
)

func OnStartup(ctx context.Context) error {
	log.S.Debug("Initializing application state")

	if config.C.EnableCache {
		log.S.Debug("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = cache.New(ctx)
		if err != nil {
			log.S.Debug(
				"Error in the MongoDB client initialization",
			)
			return err
		}
		log.S.Debug("MongoDB client initialized")
	}

	if config.C.Metadata.Output == config.MetadataOutputClickhouse {
		log.S.Debug("Initializing ClickHouse client")
		var err error
		state.AppState.ClickHouseClient, err = clickhouse.New(
			config.C.Metadata.Connection.Host,
			config.C.Metadata.Connection.Port,
			config.C.Metadata.Connection.Database,
			config.C.Metadata.Connection.Username,
			config.C.Metadata.Connection.Password,
		)
		if err != nil {
			log.S.Debug(
				"Error in the ClickHouse client initialization",
			)
			return err
		}
		log.S.Debug("ClickHouse client initialized")

		log.S.Debug("Initializing metadata queue monitor")
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		log.S.Debug("Metadata queue monitor has been launched")
	}

	log.S.Debug("Initializing Fetcher")
	state.AppState.Fetcher = fetcher.New(ctx, state.AppState.MongoClient)
	log.S.Debug("Fetcher initialized")

	log.S.Debug("Initializing Parser")
	state.AppState.Parser = parser.New()
	log.S.Debug("Parser initialized")

	log.S.Debug("Application state initialized")
	return nil
}

func OnShutdown() {
	if state.AppState.Fetcher != nil {
		log.S.Debug("Shutting down Fetcher")
		state.AppState.Fetcher.Close()
		log.S.Debug("Fetcher shutdown complete")
	}

	if state.AppState.MongoClient != nil {
		log.S.Debug("Shutting down MongoDB client")
		err := state.AppState.MongoClient.Close()
		if err != nil {
			log.S.Debug("Error in MongoDB client shutdown")
		} else {
			log.S.Debug("MongoDB client shutdown complete")
		}
	}

	if state.AppState.ClickHouseClient != nil {
		log.S.Debug("Shutting down ClickHouse client")
		state.AppState.ClickHouseClient.Close()
		log.S.Debug("ClickHouse client shutdown complete")
	}
}
