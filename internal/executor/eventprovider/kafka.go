package eventprovider

import (
	"context"
	"sync"

	"github.com/goccy/go-json"

	"crawler/internal/executor/config"
	"crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
)

type KafkaEventProvider struct {
	producer *kafka.Producer
	consumer *kafka.Consumer

	cfg *config.KafkaConfig
}

func NewKafkaEventProvider(
	producer *kafka.Producer,
	consumer *kafka.Consumer,
	cfg *config.KafkaConfig,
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

func (k KafkaEventProvider) Fire(
	ctx context.Context,
	event messaging.Event,
) error {
	var eventType messaging.EventType

	switch event.(type) {
	case messaging.ScraperResponseEvent:
		eventType = messaging.EventTypeScraperResponse
	case messaging.ScraperRequestEvent:
		eventType = messaging.EventTypeScraperRequest
	case messaging.IncomingRequestEvent:
		eventType = messaging.EventTypeIncomingRequest
	}

	otelzap.S().Ctx(ctx).Debugw("Firing event", "event_type", string(eventType))

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return k.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &k.cfg.EventsTopic,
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
				Value: []byte(eventType),
			},
		},
	}, nil)
}

// StartMessageRelay starts Kafka consumer workers that relay messages to Go channels
func (k KafkaEventProvider) StartMessageRelay(
	ctx context.Context,
	channels *eventprocessing.ChannelState,
	wg *sync.WaitGroup,
) error {
	workerCount := k.cfg.ConsumerWorkers
	wg.Add(workerCount)
	for range workerCount {
		go func() {
			defer func() {
				wg.Done()
				zap.S().Debug("Kafka consumer worker is closed")
			}()
			k.messageRelayWorker(ctx, channels)
		}()
	}
	zap.S().Infow(
		"Started Kafka consumer workers",
		"count", workerCount,
	)
	return nil
}

// messageRelayWorker reads messages from Kafka and relays them to Go channels
func (k KafkaEventProvider) messageRelayWorker(
	ctx context.Context,
	channels *eventprocessing.ChannelState,
) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			zap.S().Debug("Waiting for message")
			m, err := k.consumer.ReadMessage(-1)
			if err != nil {
				zap.S().Errorw("reading Kafka message", "error", err)
				break
			}
			zap.S().Debug("Message received")
			if len(m.Headers) < 2 {
				// Message will be ignored - no error to return
			} else {
				err := k.routeMessage(messaging.EventType(m.Headers[1].Value), channels, m)
				if err != nil {
					zap.S().Errorw("routing Kafka message", "error", err)
				}
			}
		}
	}
}

// routeMessage routes Kafka messages to appropriate channels based on event type
func (k KafkaEventProvider) routeMessage(
	eventType messaging.EventType,
	channels *eventprocessing.ChannelState,
	m *kafka.Message,
) error {
	switch eventType {
	case messaging.EventTypeIncomingRequest:
		return writeMessage(channels.IncomingRequests, m)
	case messaging.EventTypeScraperRequest:
		return writeMessage(channels.ScraperRequests, m)
	case messaging.EventTypeScraperResponse:
		return writeMessage(channels.ScraperResponses, m)
	default:
		zap.S().
			Warnw("Unknown event type, message will be ignored", "event_type", string(eventType))
	}
	return nil
}

// writeMessage deserializes and writes a message to the specified channel
func writeMessage[T any](
	channel chan T,
	m *kafka.Message,
) error {
	var event T
	if err := json.Unmarshal(m.Value, &event); err != nil {
		return err
	}
	channel <- event
	zap.S().Debug("Kafka message sent to channel")
	return nil
}
