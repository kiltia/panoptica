// Package executor contains all functionality related to Scraper Executor service.
package executor

import (
	"context"
	"fmt"
	"sync"

	"crawler/internal/executor/config"
	"crawler/pkg/log"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
	"google.golang.org/genai"
	"resty.dev/v3"
)

type ClientWrapper[T any] struct {
	Client *T
	init   sync.Once
}

func NewClientContainer(cfg *config.Config) *ClientContainer {
	return &ClientContainer{cfg: cfg}
}

type ClientContainer struct {
	Resty  ClientWrapper[resty.Client]
	Redis  ClientWrapper[redis.Client]
	Mongo  ClientWrapper[mongo.Client]
	OpenAI ClientWrapper[openai.Client]
	Gemini ClientWrapper[genai.Client]

	cfg *config.Config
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
				Addr:     c.cfg.Redis.GetAddr(),
				Username: c.cfg.Redis.Username,
				Password: c.cfg.Redis.Password,
			},
		)

		result := c.Redis.Client.Ping(ctx)
		if result.Err() != nil || result.Val() != "PONG" {
			zap.S().Fatalw(
				"establishing connection to Redis",
				"error", result.Err(),
			)
		}

		zap.S().Info("Redis client initialized")
	})
}

func (c *ClientContainer) InitOpenAIClient() {
	c.OpenAI.init.Do(func() {
		zap.S().Info(
			"Initializing OpenAI client",
		)
		client := openai.NewClient(
			option.WithAPIKey(c.cfg.OpenAI.ApiKey),
			option.WithBaseURL(c.cfg.OpenAI.BaseUrl),
		)
		_, err := client.Chat.Completions.New(
			context.TODO(),
			openai.ChatCompletionNewParams{
				Messages: []openai.ChatCompletionMessageParamUnion{
					openai.UserMessage("Say this is a test"),
				},
				Model: "gemini-2.5-flash",
			},
		)
		if err != nil {
			zap.S().Fatalw(
				"initializing OpenAI client",
				"error", err,
			)
			return
		}
		c.OpenAI.Client = &client
		zap.S().Info("OpenAI client initialized")
	})
}

func (c *ClientContainer) initGeminiClient() {
	c.Gemini.init.Do(func() {
		zap.S().Info(
			"Initializing Gemini client",
		)
		client, err := genai.NewClient(context.TODO(), &genai.ClientConfig{
			APIKey: c.cfg.Gemini.ApiKey,
		})
		if err != nil {
			zap.S().Fatalw(
				"initializing Gemini client",
				"error", err,
			)
		}
		zap.S().Infof("Using Gemini backend: %s", client.ClientConfig().Backend)
		c.Gemini.Client = client
	})
}

func (c *ClientContainer) GetRedis(ctx context.Context) *redis.Client {
	c.InitRedisClient(ctx)
	return c.Redis.Client
}

func (c *ClientContainer) GetMongo(ctx context.Context) *mongo.Client {
	c.InitMongoClient(ctx, &c.cfg.Mongo)
	return c.Mongo.Client
}

func (c *ClientContainer) GetResty() *resty.Client {
	c.InitRestyClient()
	return c.Resty.Client
}

func (c *ClientContainer) GetOpenAI() *openai.Client {
	c.InitOpenAIClient()
	return c.OpenAI.Client
}

func (c *ClientContainer) GetGemini() *genai.Client {
	if c.cfg.Runtime.EnableLLM {
		c.initGeminiClient()
	}
	return c.Gemini.Client
}

func (c *ClientContainer) InitMongoClient(
	ctx context.Context,
	cfg *config.MongoConfig,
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
				"initializing Mongo storage provider",
				"error", err,
			)
		}

		err = client.Ping(ctx, nil)
		if err != nil {
			zap.S().Fatalw(
				"establishing connection to Mongo",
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
