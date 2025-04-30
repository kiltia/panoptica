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
	log.S.Info(
		"Initializing Kafka writer",
	)
	p, err := kafka.NewProducer(
		&kafka.ConfigMap{
			"bootstrap.servers":        cfg.Kafka.Broker,
			"allow.auto.create.topics": true,
		},
	)
	if err != nil {
		log.S.Fatalw(
			"Error while initializing Kafka producer",
			zap.Error(err),
		)
	}
	log.S.Info(
		"Kafka producer initialized",
	)

	return p
}

func initConsumer(
	ctx context.Context,
	cfg config.KafkaConfig,
	requiredTopics []string,
) *kafka.Consumer {
	log.S.Info(
		"Initializing Kafka consumer",
	)

	a, err := kafka.NewAdminClient(
		&kafka.ConfigMap{
			"bootstrap.servers": cfg.Broker,
		},
	)
	if err != nil {
		log.S.Errorw(
			"Failed to create Kafka admin client",
			zap.Error(err),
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
		log.S.Fatalw(
			"Error while creating Kafka topics",
			zap.Error(err),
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
		log.S.Fatalw(
			"Error while subscribing to topics",
			zap.Error(err),
		)
	}

	err = c.SubscribeTopics(requiredTopics, nil)
	if err != nil {
		log.S.Fatalw(
			"Error while initializing Kafka reader",
			zap.Error(err),
		)
	}

	log.S.Info(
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
		log.S.Info(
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
		log.S.Info(
			"Initializing bare event provider",
		)
		return internal.BareEventProvider{Channels: channels}
	default:
		log.S.Fatalw(
			"Unknown event provider type",
			"event_provider", cfg.Runtime.EventProvider,
		)
	}
	return nil
}

func initStorageProvider(
	ctx context.Context,
	cfg config.Config,
	clients *internal.ClientContainer,
) internal.StorageProvider {
	log.S.Info("Initializing storage provider")
	switch cfg.Runtime.StorageProvider {
	case config.StorageProviderMongo:
		return &storage.MongoStorage{Client: clients.GetMongo(ctx)}
	case config.StorageProviderRedis:
		return &storage.RedisStorage{Client: clients.GetRedis(ctx)}
	case config.StorageProviderInMemory:
		return storage.NewInMemoryStorage()
	default:
		log.S.Fatal(
			"Unknown storage provider type",
			"provider_type", cfg.Runtime.StorageProvider,
		)
	}
	return nil
}

func startWorkers(
	ctx context.Context,
	appState *internal.AppState,
	wg *sync.WaitGroup,
) {
	cfg := appState.Config

	if cfg.Runtime.EventProvider == config.EventProviderKafka {
		wg.Add(cfg.Runtime.KafkaConsumerWorkers)
		for range cfg.Runtime.KafkaConsumerWorkers {
			go func() {
				defer func() {
					wg.Done()
					log.S.Debug("Kafka consumer is closed")
				}()
				internal.KafkaReader(
					ctx,
					&appState.Channels,
					appState.EventProvider.(internal.KafkaEventProvider).Consumer,
				)
			}()
		}
	}

	{
		incomingRequestsProcessor := func() {
			defer func() {
				wg.Done()
				log.S.Debug("Incoming request processor is closed")
			}()
			internal.IncomingRequestProcessor(
				ctx,
				appState.StateProvider,
				appState.EventProvider,
				appState.PubSubProvider,
				appState.StorageProvider,
				appState.Channels.IncomingRequests,
			)
		}

		wg.Add(cfg.Runtime.IncomingRequestWorkers)
		for range cfg.Runtime.IncomingRequestWorkers {
			go incomingRequestsProcessor()
		}

		crawlerRequestsProcessor := func() {
			defer func() {
				wg.Done()
				log.S.Debug("Crawler request processor is closed")
			}()
			internal.CrawlerRequestProcessor(
				ctx,
				appState.StateProvider,
				appState.EventProvider,
				appState.PubSubProvider,
				appState.StorageProvider,
				appState.TaskExecutor,
				appState.Channels.CrawlerRequests,
			)
		}

		wg.Add(cfg.Runtime.MaxParallelRequests)
		for range cfg.Runtime.MaxParallelRequests {
			go crawlerRequestsProcessor()
		}

		crawlerResponseProcessor := func() {
			defer func() {
				wg.Done()
				log.S.Debug("Crawler response processor is closed")
			}()
			internal.CrawlerResponseProcessor(
				ctx,
				appState.StateProvider,
				appState.EventProvider,
				appState.Channels.CrawlerResponses,
			)
		}

		wg.Add(cfg.Runtime.CrawlerResponseWorkers)
		for range cfg.Runtime.CrawlerResponseWorkers {
			go crawlerResponseProcessor()
		}
	}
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

		log.S.Debug("Initializing discoverer")
		discoverer, err := discoverer.NewFromFile(
			cfg.Discoverer.PathFeatureExtractorPath,
			cfg.Discoverer.TextFeatureExtractorPath,
			cfg.Discoverer.LogisticRegressionPath,
			cfg.Discoverer.LogregThreshold,
			cfg.Discoverer.UsefulLinkThreshold,
		)
		if err != nil {
			log.S.Fatalw(
				"Error while initializing discoverer",
				zap.Error(err),
			)
		} else {
			log.S.Info("Discoverer initialized")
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
		pubsubProvider := pubsub.NewRedisPubSub(ctx, clients.GetRedis(ctx))

		go func() {
			err := pubsubProvider.Listen()
			if err != nil {
				log.S.Fatalw(
					"Error while listening to pubsub",
					zap.Error(err),
				)
			}
		}()

		appState := internal.AppState{
			WaitGroup: wg,
			Config:    &cfg,
			StateProvider: state.RedisState{
				Client: clients.GetRedis(ctx),
			},
			Channels: channelState,
			TaskExecutor: internal.RestyExecutor{
				// TODO(nrydanov): Adjust client settings here (see https://github.com/kiltia/crawler/issues/143)
				Client:     clients.GetResty(),
				Discoverer: discoverer,
				Config:     config.C.Crawler,
			},
			PubSubProvider:  pubsubProvider,
			EventProvider:   initEventProvider(ctx, cfg, channelState),
			StorageProvider: storageProvider,
		}

		startWorkers(ctx, &appState, wg)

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
		log.S.Info("Application started")
	})
}
