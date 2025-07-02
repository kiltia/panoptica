package main

import (
	"context"

	"crawler/internal/executor"
	"crawler/internal/executor/config"
	ep "crawler/internal/executor/eventprocessing"
	eprovider "crawler/internal/executor/eventprovider"
	"crawler/internal/executor/pubsub"
	"crawler/internal/executor/state"
	"crawler/internal/executor/storage"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/joho/godotenv"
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
	channels ep.ChannelState,
) ep.EventProvider {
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
		return eprovider.KafkaEventProvider{
			Producer: producer, Consumer: consumer,
		}
	case config.EventProviderBare:
		zap.S().Info(
			"Initializing bare event provider",
		)
		return eprovider.BareEventProvider(channels)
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
	clients *executor.ClientContainer,
) ep.StorageProvider {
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
	clients *executor.ClientContainer,
) ep.RequestStateProvider {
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
	clients *executor.ClientContainer,
) ep.PubSubProvider {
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

func init() {
	_ = godotenv.Load()
}
