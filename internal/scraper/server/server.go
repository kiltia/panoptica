package server

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/mongodb"
	"crawler/internal/noop"
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/state"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.uber.org/zap"
)

func initMongoClient(ctx context.Context, cfg *config.MongoConfig) (*mongo.Client, error) {
	client, err := mongo.Connect(
		ctx,
		options.Client().SetAuth(options.Credential{
			Username: cfg.Username,
			Password: cfg.Password,
		}).SetHosts(
			[]string{
				fmt.Sprintf(
					"%s:%s",
					cfg.Host,
					cfg.Port,
				),
			},
		),
	)
	if err != nil {
		return nil, err
	}

	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err = client.Ping(pingCtx, readpref.Primary())
	if err != nil {
		return nil, err
	}

	return client, nil
}

func initCache(ctx context.Context, cfg *config.Config) {
	if cfg.EnableCache {

	}
}

func OnStartup(ctx context.Context, cfg *config.Config) error {
	zap.S().Debug("Initializing application state")

	if cfg.EnableCache {
		zap.S().Info("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = initMongoClient(ctx, &cfg.Mongo)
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
	var simpleCache fetcher.PageCache
	var robotsCache fetcher.RobotsCache
	var headlessCache fetcher.PageCache
	if cfg.EnableCache {
		simpleCache, err = mongodb.NewRepository(
			ctx,
			state.AppState.MongoClient,
			mongodb.CollectionFastRotateSimple,
			&cfg.Mongo,
		)
		if err != nil {
			return err
		}
		headlessCache, err = mongodb.NewRepository(
			ctx,
			state.AppState.MongoClient,
			mongodb.CollectionFastRotateHeadless,
			&cfg.Mongo,
		)
		if err != nil {
			return err
		}
		robotsCache, err = mongodb.NewRepository(
			ctx,
			state.AppState.MongoClient,
			mongodb.CollectionRobots,
			&cfg.Mongo,
		)
		if err != nil {
			return err
		}
	} else {
		simpleCache = noop.NewNoopPageCache()
		headlessCache = noop.NewNoopPageCache()
		robotsCache = noop.NewNoopRobotsCache()
	}
	state.AppState.Fetcher, err = fetcher.NewFetcher(
		ctx,
		cfg,
		simpleCache,
		robotsCache,
		headlessCache,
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
		err := state.AppState.MongoClient.Disconnect(context.TODO())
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
