package server

import (
	"context"

	"crawler/internal/cache"
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/state"

	"go.uber.org/zap"
)

func OnStartup(ctx context.Context) error {
	zap.S().Debug("Initializing application state")

	if config.C.EnableCache {
		zap.S().Debug("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = cache.New(ctx)
		if err != nil {
			zap.S().Debug(
				"Error in the MongoDB client initialization",
			)
			return err
		}
		zap.S().Debug("MongoDB client initialized")
	}

	if config.C.Metadata.Output == config.MetadataOutputClickhouse {
		zap.S().Debug("Initializing ClickHouse client")
		var err error
		state.AppState.ClickHouseClient, err = clickhouse.New(
			config.C.Metadata.Connection.Host,
			config.C.Metadata.Connection.Port,
			config.C.Metadata.Connection.Database,
			config.C.Metadata.Connection.Username,
			config.C.Metadata.Connection.Password,
		)
		if err != nil {
			zap.S().Debug(
				"Error in the ClickHouse client initialization",
			)
			return err
		}
		zap.S().Debug("ClickHouse client initialized")

		zap.S().Debug("Initializing metadata queue monitor")
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		zap.S().Debug("Metadata queue monitor has been launched")
	}

	zap.S().Debug("Initializing Fetcher")
	var err error
	state.AppState.Fetcher, err = fetcher.New(ctx, state.AppState.MongoClient)
	if err != nil {
		return err
	}
	zap.S().Debug("Fetcher initialized")

	zap.S().Debug("Initializing Parser")
	state.AppState.Parser = parser.New()
	zap.S().Debug("Parser initialized")

	zap.S().Debug("Application state initialized")
	return nil
}

func OnShutdown() {
	if state.AppState.Fetcher != nil {
		zap.S().Debug("Shutting down Fetcher")
		state.AppState.Fetcher.Close()
		zap.S().Debug("Fetcher shutdown complete")
	}

	if state.AppState.MongoClient != nil {
		zap.S().Debug("Shutting down MongoDB client")
		err := state.AppState.MongoClient.Close()
		if err != nil {
			zap.S().Debug("Error in MongoDB client shutdown")
		} else {
			zap.S().Debug("MongoDB client shutdown complete")
		}
	}

	if state.AppState.ClickHouseClient != nil {
		zap.S().Debug("Shutting down ClickHouse client")
		state.AppState.ClickHouseClient.Close()
		zap.S().Debug("ClickHouse client shutdown complete")
	}
}
