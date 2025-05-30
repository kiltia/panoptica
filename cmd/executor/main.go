package main

import (
	"context"
	"sync"

	"crawler/cmd/executor/handlers"
	"crawler/internal/discoverer"
	internal "crawler/internal/executor"
	"crawler/internal/executor/config"
	"crawler/internal/executor/pubsub"
	"crawler/internal/executor/state"
	"crawler/internal/executor/storage"
	"crawler/internal/server"
	pubconfig "crawler/pkg/config"
	"crawler/pkg/execution"
	"crawler/pkg/log"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/gin-gonic/gin"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

func initProducer(
	cfg config.Config,
) *kafka.Producer {
	zap.S().Info(
		"Initializing Kafka writer",
	)
	p, err := kafka.NewProducer(
		&kafka.ConfigMap{
			"bootstrap.servers":        cfg.Kafka.Broker,
			"allow.auto.create.topics": true,
		},
	)
	if err != nil {
		zap.S().Fatalw(
			"Error while initializing Kafka producer",
			"error", err,
		)
	}
	zap.S().Info(
		"Kafka producer initialized",
	)

	return p
}

func initConsumer(
	ctx context.Context,
	cfg config.KafkaConfig,
	requiredTopics []string,
) *kafka.Consumer {
	zap.S().Info(
		"Initializing Kafka consumer",
	)

	a, err := kafka.NewAdminClient(
		&kafka.ConfigMap{
			"bootstrap.servers": cfg.Broker,
		},
	)
	if err != nil {
		zap.S().Fatalw(
			"Failed to create Kafka admin client",
			"error", err,
		)
	}

	topicSpecs := make([]kafka.TopicSpecification, len(requiredTopics))
	for i, topic := range requiredTopics {
		topicSpecs[i] = kafka.TopicSpecification{
			Topic:             topic,
			NumPartitions:     cfg.InputTopicPartitions,
			ReplicationFactor: cfg.InputTopicReplication,
		}
	}

	if _, err := a.CreateTopics(ctx,
		topicSpecs,
	); err != nil {
		zap.S().Fatalw(
			"Error while creating Kafka topics",
			"error", err,
		)
	}

	c, err := kafka.NewConsumer(
		&kafka.ConfigMap{
			"bootstrap.servers": cfg.Broker,
			"group.id":          cfg.GroupID,
			"group.instance.id": 0,
		},
	)
	if err != nil {
		zap.S().Fatalw(
			"Error while subscribing to topics",
			"error", err,
		)
	}

	err = c.SubscribeTopics(requiredTopics, nil)
	if err != nil {
		zap.S().Fatalw(
			"Error while initializing Kafka reader",
			"error", err,
		)
	}

	zap.S().Info(
		"Kafka reader initialized successfully",
	)

	return c
}

func initEventProvider(
	ctx context.Context,
	cfg config.Config,
	channels internal.ChannelState,
) internal.EventProvider {
	switch cfg.Runtime.EventProvider {
	case config.EventProviderKafka:
		zap.S().Info(
			"Initializing Kafka event provider",
		)
		consumer := initConsumer(
			ctx,
			cfg.Kafka,
			[]string{
				cfg.Kafka.EventsTopic,
			},
		)
		producer := initProducer(cfg)
		return internal.KafkaEventProvider{
			Producer: producer, Consumer: consumer,
		}
	case config.EventProviderBare:
		zap.S().Info(
			"Initializing bare event provider",
		)
		return internal.BareEventProvider{Channels: channels}
	default:
		zap.S().Fatalw(
			"Unknown event provider type",
			"event_provider", string(cfg.Runtime.EventProvider),
		)
	}
	return nil
}

func initStorageProvider(
	ctx context.Context,
	cfg config.Config,
	clients *internal.ClientContainer,
) internal.StorageProvider {
	zap.S().Info("Initializing storage provider")
	switch cfg.Runtime.StorageProvider {
	case config.StorageProviderMongo:
		return &storage.MongoStorage{Client: clients.GetMongo(ctx)}
	case config.StorageProviderRedis:
		return &storage.RedisStorage{Client: clients.GetRedis(ctx)}
	case config.StorageProviderInMemory:
		return storage.NewInMemoryStorage()
	default:
		zap.S().Fatalw(
			"Unknown storage provider type",
			"provider_type", string(cfg.Runtime.StorageProvider),
		)
	}
	return nil
}

func initStateProvider(
	ctx context.Context,
	cfg config.Config,
	clients *internal.ClientContainer,
) internal.RequestStateProvider {
	switch cfg.Runtime.StateProvider {
	case config.StateProviderRedis:
		return state.RedisState{
			Client: clients.GetRedis(ctx),
		}
	case config.StateProviderInMemory:
		return state.NewInMemoryState()
	default:
		zap.S().Fatalw(
			"Unknown state provider type",
			"provider_type", string(cfg.Runtime.StateProvider),
		)
	}
	return nil
}

func initPubSubProvider(
	ctx context.Context,
	cfg config.Config,
	clients *internal.ClientContainer,
) internal.PubSubProvider {
	switch cfg.Runtime.PubSubProvider {
	case config.PubSubProviderRedis:
		return pubsub.NewRedisPubSub(ctx, clients.GetRedis(ctx))
	case config.PubSubProviderInMemory:
		return pubsub.NewInMemoryPubSub()
	default:
		zap.S().Fatalw(
			"Unknown pubsub provider type",
			"provider_type", string(cfg.Runtime.PubSubProvider),
		)
	}
	return nil
}

func main() {
	var sharedCfg pubconfig.Config
	pubconfig.Load(&sharedCfg) // initialize the shared config
	pubconfig.Load(&config.C)  // initialize the service config
	cfg := config.C

	log.Init(sharedCfg.Log)

	execution.Launch(func(ctx context.Context, wg *sync.WaitGroup) {
		gin.SetMode(sharedCfg.Server.Mode)

		// NOTE(nrydanov): Container can panic later if some of the clients
		// can't be initialized. It's okay.
		clients := internal.ClientContainer{Cfg: cfg}

		zap.S().Debug("Initializing discoverer")
		discoverer, err := discoverer.NewFromFile(
			cfg.Discoverer.PathFeatureExtractorPath,
			cfg.Discoverer.TextFeatureExtractorPath,
			cfg.Discoverer.LogisticRegressionPath,
			cfg.Discoverer.LogregThreshold,
			cfg.Discoverer.UsefulLinkThreshold,
		)
		if err != nil {
			zap.S().Fatalw(
				"Error while initializing discoverer",
				"error", err,
			)
		} else {
			zap.S().Info("Discoverer initialized")
		}

		channelState := internal.ChannelState{
			IncomingRequests: make(
				chan *internal.IncomingRequestEvent,
				cfg.Runtime.ChannelBufferSize,
			),
			CrawlerRequests: make(
				chan *internal.CrawlerRequestEvent,
				cfg.Runtime.ChannelBufferSize,
			),
			CrawlerResponses: make(
				chan *internal.CrawlerResponseEvent,
				cfg.Runtime.ChannelBufferSize,
			),
		}

		storageProvider := initStorageProvider(ctx, cfg, &clients)
		// NOTE(nrydanov): Currently the only one implementation
		pubsubProvider := initPubSubProvider(ctx, cfg, &clients)

		go func() {
			err := pubsubProvider.Listen()
			if err != nil {
				zap.S().Fatalw(
					"Error while listening to pubsub",
					"error", err,
				)
			}
		}()

		eventProcessor := internal.NewEventHandler(
			initStateProvider(ctx, cfg, &clients),
			initEventProvider(ctx, cfg, channelState),
			pubsubProvider,
			storageProvider,
			internal.RestyExecutor{
				// TODO(nrydanov): Adjust client settings here (see https://github.com/kiltia/crawler/issues/143)
				Client:     clients.GetResty(),
				Discoverer: discoverer,
				Config:     config.C.Crawler,
			},
		)

		appState := internal.AppState{
			WaitGroup:      wg,
			Config:         &cfg,
			Channels:       channelState,
			EventProcessor: eventProcessor,
		}

		eventProcessor.StartWorkers(ctx, &appState, wg)

		e := gin.New()

		g := e.Group("")
		{
			g.GET("/parse", func(c *gin.Context) {
				handlers.GetParse(c, &appState)
			})
			g.GET("/ping", func(c *gin.Context) {
				handlers.GetPing(c)
			})
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			server.Start(ctx, e, sharedCfg.Server)
		}()
		zap.S().Info("Application started")
	})
}
