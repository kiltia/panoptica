package server

import (
	"context"

	"crawler/internal/cache"
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/state"
	"crawler/pkg/dnscache"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func OnStartup(ctx context.Context, cfg *config.Config) error {
	zap.S().Debug("Initializing application state")

	if cfg.EnableCache {
		zap.S().Debug("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = cache.NewMongoClient(ctx, &cfg.Mongo)
		if err != nil {
			zap.S().Debug(
				"Error in the MongoDB client initialization",
			)
			return err
		}
		zap.S().Debug("MongoDB client initialized")
	}

	if cfg.Metadata.Output == config.MetadataOutputClickhouse {
		zap.S().Debug("Initializing ClickHouse client")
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
		zap.S().Debug("ClickHouse client initialized")

		zap.S().Debug("Initializing metadata queue monitor")
		go state.AppState.ClickHouseClient.QueueMonitor(ctx)
		zap.S().Debug("Metadata queue monitor has been launched")
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.GetAddr(),
	})

	var err error
	var dnsCache dnscache.DNSCache
	zap.S().Infow("Initializing DNS cache", "type", cfg.DNSCache)
	switch cfg.DNSCache {
	case dnscache.DNSCacheNameInMemory:
		inmemory := dnscache.NewInMemoryCache()
		inmemory.Logger = zap.S()
		dnsCache = inmemory
	case dnscache.DNSCacheNameRedis:
		redisCache := dnscache.NewRedisCache(redisClient)
		redisCache.Logger = zap.S()
		dnsCache = redisCache
	case dnscache.DNSCacheNameNoop:
		dnsCache = &dnscache.NoopCache{}
	}
	zap.S().Debug("Initializing Fetcher")
	state.AppState.Fetcher, err = fetcher.NewFetcher(
		ctx,
		cfg,
		state.AppState.MongoClient,
		dnsCache,
	)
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
