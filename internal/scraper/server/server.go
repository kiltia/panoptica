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

func OnStartup(ctx context.Context, cfg *config.Config) error {
	zap.S().Debug("Initializing application state")

	if cfg.EnableCache {
		zap.S().Info("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = cache.NewMongoClient(ctx, &cfg.Mongo)
		if err != nil {
			zap.S().Debug(
				"Error in the MongoDB client initialization",
			)
			return err
		}
		zap.S().Info("MongoDB client initialized")
	}

	if cfg.Metadata.Output == config.MetadataOutputClickhouse {
		zap.S().Info("Initializing ClickHouse client")
		var err error
		state.AppState.ClickHouseClient, err = clickhouse.NewMetadataClient(
			&cfg.Metadata,
		)
		if err != nil {
			zap.S().Debug(
				"Error in the ClickHouse client initialization",
			)
			return err
		}
		zap.S().Info("ClickHouse client initialized")

		zap.S().Info("Initializing metadata queue monitor")
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		zap.S().Info("Metadata queue monitor has been launched")
	}

	zap.S().Info("Initializing Fetcher")
	var err error
	state.AppState.Fetcher, err = fetcher.NewFetcher(
		ctx,
		cfg,
		state.AppState.MongoClient,
	)
	if err != nil {
		return err
	}
	zap.S().Info("Fetcher initialized")

	zap.S().Info("Initializing Parser")
	state.AppState.Parser = parser.New()
	zap.S().Info("Parser initialized")

	zap.S().Info("Application state initialized")
	return nil
}

func OnShutdown() {
	if state.AppState.Fetcher != nil {
		zap.S().Info("Shutting down Fetcher")
		state.AppState.Fetcher.Close()
		zap.S().Info("Fetcher shutdown complete")
	}

	if state.AppState.MongoClient != nil {
		zap.S().Info("Shutting down MongoDB client")
		err := state.AppState.MongoClient.Close()
		if err != nil {
			zap.S().Info("Error in MongoDB client shutdown")
		} else {
			zap.S().Info("MongoDB client shutdown complete")
		}
	}

	if state.AppState.ClickHouseClient != nil {
		zap.S().Info("Shutting down ClickHouse client")
		state.AppState.ClickHouseClient.Close()
		zap.S().Info("ClickHouse client shutdown complete")
	}
}
