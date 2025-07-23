package eventprovider

import (
	"encoding/json"

	"crawler/internal/executor/config"

	"crawler/internal/executor/messaging"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type KafkaEventProvider struct {
	producer *kafka.Producer
	consumer *kafka.Consumer

	cfg *config.Config
}

func NewKafkaEventProvider(
	producer *kafka.Producer,
	consumer *kafka.Consumer,
	cfg *config.Config,
) *KafkaEventProvider {
	return &KafkaEventProvider{
		producer: producer,
		consumer: consumer,
		cfg:      cfg,
	}
}

func (k KafkaEventProvider) GetConsumer() *kafka.Consumer {
	return k.consumer
}

func (k KafkaEventProvider) FireScraperResponse(
	logger *zap.SugaredLogger,
	r messaging.ScraperResponseEvent,
) error {
	logger.Debug(
		"Firing ScraperResponseEvent",
	)

	payload, err := json.Marshal(messaging.ScraperResponseEvent{
		RequestID: r.RequestID,
		Domain:    r.Domain,
	})
	if err != nil {
		return err
	}

	err = k.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &k.cfg.Kafka.EventsTopic,
			Partition: kafka.PartitionAny,
		},
		Value: payload,
		Headers: []kafka.Header{
			{
				Key:   "request_id",
				Value: []byte(uuid.New().String()),
			},
			{
				Key:   "event_type",
				Value: []byte(messaging.EventTypeScraperResponse),
			},
		},
	}, nil)
	if err != nil {
		return err
	}

	return nil
}

func (k KafkaEventProvider) FireScraperRequest(
	logger *zap.SugaredLogger,
	r messaging.ScraperRequestEvent,
) error {
	logger.Debug(
		"Firing ScraperRequestEvent",
	)
	payload, err := json.Marshal(r)
	if err != nil {
		return err
	}

	return k.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &k.cfg.Kafka.EventsTopic,
			Partition: kafka.PartitionAny,
		},
		Value: payload,
		Headers: []kafka.Header{
			{
				Key:   "request_id",
				Value: []byte(uuid.New().String()),
			},
			{
				Key:   "event_type",
				Value: []byte(messaging.EventTypeScraperRequest),
			},
		},
	}, nil)
}

func (k KafkaEventProvider) FireIncomingRequest(
	logger *zap.SugaredLogger,
	r messaging.IncomingRequestEvent,
) error {
	logger.Debug(
		"Firing IncomingRequestEvent",
	)
	payload, err := json.Marshal(r)
	if err != nil {
		return err
	}

	return k.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &k.cfg.Kafka.EventsTopic,
			Partition: kafka.PartitionAny,
		},
		Value: payload,
		Headers: []kafka.Header{
			{
				Key:   "request_id",
				Value: []byte(uuid.New().String()),
			},
			{
				Key:   "event_type",
				Value: []byte(messaging.EventTypeIncomingRequest),
			},
		},
	}, nil)
}
