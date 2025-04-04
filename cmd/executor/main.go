package main

import (
	"context"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"crawler/cmd/executor/server"
	"crawler/internal/discoverer"
	"crawler/internal/executor"
	"crawler/internal/executor/config"
	"crawler/internal/executor/state"
	"crawler/pkg/log"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	redis "github.com/redis/go-redis/v9"
	_ "go.uber.org/automaxprocs"
	"resty.dev/v3"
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
		log.S.Fatal(
			"Error while initializing Kafka producer",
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
		log.S.Error(
			"Failed to create Kafka admin client",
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
		log.S.Fatal(
			"Error while creating Kafka topics",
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
		log.S.Fatal(
			"Error while subscribing to topics",
		)
	}

	err = c.SubscribeTopics(requiredTopics, nil)
	if err != nil {
		log.S.Fatal(
			"Error while initializing Kafka reader",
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
		log.S.Fatal(
			"Unknown event provider type",
		)
	}
	return nil
}

func startWorkers(
	ctx context.Context,
	appState *internal.AppState,
) *sync.WaitGroup {
	var wg sync.WaitGroup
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

		for range cfg.Runtime.CrawlerResponseWorkers {
			go crawlerResponseProcessor()
		}
	}

	wg.Add(1)
	go server.Launch(appState)

	return &wg
}

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()
	config.LoadConfig(ctx)
	cfg := config.C
	log.Init(&cfg.Log)
	defer log.S.Sync()
	var wg *sync.WaitGroup

	log.S.Info(
		"Initializing Dragonfly connection",
	)

	redisClient := redis.NewClient(
		&redis.Options{
			Addr: cfg.Redis.Host,
		},
	)

	log.S.Info("Dragonfly client initialized")

	log.S.Debug("Initializing discoverer")
	discoverer, err := discoverer.NewFromFile(
		cfg.Discoverer.PathFeatureExtractorPath,
		cfg.Discoverer.TextFeatureExtractorPath,
		cfg.Discoverer.LogisticRegressionPath,
		cfg.Discoverer.LogregThreshold,
		cfg.Discoverer.UsefulLinkThreshold,
	)
	if err != nil {
		log.S.Fatal(
			"Error while initializing discoverer",
		)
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

	appState := internal.AppState{
		WaitGroup: wg,
		Config:    &cfg,
		StateProvider: state.RedisState{
			Client: redisClient,
		},
		Channels: channelState,
		TaskExecutor: internal.RestyExecutor{
			// TODO(nrydanov): Adjust client settings here (see https://github.com/kiltia/crawler/issues/143)
			Client:     resty.New(),
			Discoverer: discoverer,
			Config:     config.C.Http,
		},
		PubSubProvider: internal.RedisPubSub{Client: redisClient},
		EventProvider:  initEventProvider(ctx, cfg, channelState),
	}

	wg = startWorkers(ctx, &appState)

	log.S.Info("Application started")

	<-ctx.Done() // wait for the termination signal
	log.S.Info(
		"Shutting down gracefully, Ctrl+C to force.",
	)

	done := make(
		chan bool,
	)

	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		log.S.Info(
			"All work is done, shutting down",
		)
	case <-time.After(10 * time.Second):
		log.S.Info(
			"Shutdown timeout exceeded, forcefully shutting down",
		)
	}
}
