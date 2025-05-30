package internal

import (
	"context"
	"fmt"
	"sync"

	"crawler/internal/executor/config"
	"crawler/pkg/log"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
	"resty.dev/v3"
)

type ClientWrapper[T any] struct {
	Client *T
	init   sync.Once
}

type ClientContainer struct {
	Resty ClientWrapper[resty.Client]
	Redis ClientWrapper[redis.Client]
	Mongo ClientWrapper[mongo.Client]

	Cfg config.Config
}

func (c *ClientContainer) InitRedisClient(ctx context.Context) {
	c.Redis.init.Do(func() {
		zap.S().Info(
			"Initializing Redis client",
		)

		// NOTE(nrydanov): This is quickfix to suppress redis logging
		// but it actually should be replaced with binding zap
		redis.SetLogger(log.NoopLogger{})

		c.Redis.Client = redis.NewClient(
			&redis.Options{
				Addr:     config.C.Redis.GetAddr(),
				Username: config.C.Redis.Username,
				Password: config.C.Redis.Password,
			},
		)

		result := c.Redis.Client.Ping(ctx)
		if result.Err() != nil || result.Val() != "PONG" {
			zap.S().Fatalw(
				"Can't establish connection to Redis",
				"error", result.Err(),
			)
		}

		zap.S().Info("Redis client initialized")
	})
}

func (c *ClientContainer) GetRedis(ctx context.Context) *redis.Client {
	c.InitRedisClient(ctx)
	return c.Redis.Client
}

func (c *ClientContainer) GetMongo(ctx context.Context) *mongo.Client {
	c.InitMongoClient(ctx, c.Cfg.Mongo)
	return c.Mongo.Client
}

func (c *ClientContainer) GetResty() *resty.Client {
	c.InitRestyClient()
	return c.Resty.Client
}

func (c *ClientContainer) InitMongoClient(
	ctx context.Context,
	cfg config.MongoConfig,
) {
	c.Mongo.init.Do(func() {
		zap.S().Info(
			"Initializing Mongo storage provider",
		)
		client, err := mongo.Connect(
			options.Client().ApplyURI(fmt.Sprintf(
				"mongodb://%s:%s@%s",
				cfg.Username,
				cfg.Password,
				cfg.GetAddr(),
			)),
		)
		if err != nil {
			zap.S().Fatalw(
				"Error while initializing Mongo storage provider",
				"error", err,
			)
		}

		err = client.Ping(ctx, nil)
		if err != nil {
			zap.S().Fatalw(
				"Can't establish connection to Mongo",
				"error", err,
			)
		}

		c.Mongo.Client = client
	})
}

func (c *ClientContainer) InitRestyClient() {
	c.Resty.init.Do(func() {
		zap.S().Info(
			"Initializing Resty client",
		)
		c.Resty.Client = resty.New()
	})
}
