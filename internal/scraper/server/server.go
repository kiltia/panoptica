package server

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/mongodb"
	"crawler/internal/noop"
	"crawler/internal/scraper"
	"crawler/internal/scraper/config"
	"crawler/internal/scraper/parser"
	"crawler/internal/scraper/state"
	"crawler/pkg/dnscache"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.uber.org/zap"
)

func initMongoClient(
	ctx context.Context,
	cfg *config.MongoConfig,
) (*mongo.Client, error) {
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

func OnStartup(ctx context.Context, cfg *config.Config) error {
	zap.S().Debug("Initializing application state")

	if cfg.EnableCache {
		zap.S().Info("Initializing MongoDB client")
		var err error
		state.AppState.MongoClient, err = initMongoClient(ctx, &cfg.Mongo)
		if err != nil {
			return fmt.Errorf("initializing mongodb: %w", err)
		}
		zap.S().Info("MongoDB client initialized")
	}

	zap.S().Info("Initializing Fetcher")
	var err error
	var simpleCache scraper.PageCache
	var robotsCache scraper.RobotsCache
	var headlessCache scraper.PageCache
	if cfg.EnableCache {
		simpleCache, err = mongodb.NewRepository(
			ctx,
			state.AppState.MongoClient,
			mongodb.CollectionFastRotateSimple,
			&cfg.Mongo,
		)
		if err != nil {
			return fmt.Errorf("creating simple cache: %w", err)
		}
		headlessCache, err = mongodb.NewRepository(
			ctx,
			state.AppState.MongoClient,
			mongodb.CollectionFastRotateHeadless,
			&cfg.Mongo,
		)
		if err != nil {
			return fmt.Errorf("creating headless cache: %w", err)
		}
		robotsCache, err = mongodb.NewRepository(
			ctx,
			state.AppState.MongoClient,
			mongodb.CollectionRobots,
			&cfg.Mongo,
		)
		if err != nil {
			return fmt.Errorf("creating robots cache: %w", err)
		}
	} else {
		simpleCache = noop.NewNoopPageCache()
		headlessCache = noop.NewNoopPageCache()
		robotsCache = noop.NewNoopRobotsCache()
	}

	redisClient := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.GetAddr(),
	})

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
	state.AppState.Scraper, err = scraper.NewScraper(
		ctx,
		cfg,
		simpleCache,
		robotsCache,
		headlessCache,
		parser.New(),
		dnsCache,
	)
	if err != nil {
		return fmt.Errorf("initializing scraper: %w", err)
	}
	zap.S().Info("Scraper initialized")

	zap.S().Info("Application state initialized")
	return nil
}

func OnShutdown() {
	if state.AppState.Scraper != nil {
		zap.S().Info("Shutting down Fetcher")
		state.AppState.Scraper.Close()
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
