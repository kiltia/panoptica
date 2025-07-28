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
	Producer *kafka.Producer
	Consumer *kafka.Consumer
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
		logger.Error(
			"Error while marshalling ScraperResponseEvent",
		)
		return err
	}

	err = k.Producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &config.C.Kafka.EventsTopic,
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
		logger.Error(
			"Error while marshalling ScraperRequestEvent",
			err,
		)
		return err
	}

	return k.Producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &config.C.Kafka.EventsTopic,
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

	return k.Producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &config.C.Kafka.EventsTopic,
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
