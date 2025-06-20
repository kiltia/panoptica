package executor

import (
	"encoding/json"
	"time"

	"crawler/internal/executor/config"
	"crawler/pkg/dto"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type EventType string

const (
	EventTypeIncomingRequest EventType = "incoming_request"
	EventTypeCrawlerRequest  EventType = "crawler_request"
	EventTypeScraperResponse EventType = "crawler_response"
)

type ScraperResponseEvent struct {
	RequestId uuid.UUID `json:"request_id"`
	Domain    string    `json:"domain"`
}

type IncomingRequestEvent struct {
	RequestId uuid.UUID                `json:"request_id"`
	Domain    string                   `json:"-"`
	Request   dto.ExecutorRequest      `json:"request"`
	RespCh    chan *dto.ScrapeResponse `json:"-"`
	ErrCh     chan error               `json:"-"`
}

type ScraperRequestEvent struct {
	RequestId    uuid.UUID     `json:"request_id"`
	Domain       string        `json:"domain"`
	SimpleWait   time.Duration `json:"simple_wait"`
	HeadlessWait time.Duration `json:"headless_wait"`
}

func (r *ScraperRequestEvent) AddExternalData(
	external *IncomingRequestEvent,
) {
	*r = ScraperRequestEvent{
		RequestId: external.RequestId,
		Domain:    external.Domain,
	}
}

type BareEventProvider struct {
	IncomingRequests chan *IncomingRequestEvent
	CrawlerRequests  chan *ScraperRequestEvent
	ScraperResponses chan *ScraperResponseEvent
}

func (p BareEventProvider) FireScraperResponse(
	_ *zap.SugaredLogger,
	r *ScraperResponseEvent,
) error {
	p.ScraperResponses <- r
	return nil
}

func (p BareEventProvider) FireScraperRequest(
	_ *zap.SugaredLogger,
	r *ScraperRequestEvent,
) error {
	p.CrawlerRequests <- r
	return nil
}

func (p BareEventProvider) FireIncomingRequest(
	_ *zap.SugaredLogger,
	r *IncomingRequestEvent,
) error {
	p.IncomingRequests <- r
	return nil
}

type KafkaEventProvider struct {
	Producer *kafka.Producer
	Consumer *kafka.Consumer
}

func (k KafkaEventProvider) FireScraperResponse(
	logger *zap.SugaredLogger,
	r *ScraperResponseEvent,
) error {
	logger.Debug(
		"Firing ScraperResponseEvent",
	)

	payload, err := json.Marshal(ScraperResponseEvent{
		RequestId: r.RequestId,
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
				Value: []byte(EventTypeScraperResponse),
			},
		},
	}, nil)
	if err != nil {
		logger.Errorw("Error while sending message to Kafka", zap.Error(err))
		return err
	}

	return nil
}

func (k KafkaEventProvider) FireScraperRequest(
	logger *zap.SugaredLogger,
	r *ScraperRequestEvent,
) error {
	logger.Debug(
		"Firing CrawlerRequestEvent",
	)
	payload, err := json.Marshal(r)
	if err != nil {
		logger.Error(
			"Error while marshalling CrawlerRequestEvent",
			err,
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
				Value: []byte(EventTypeCrawlerRequest),
			},
		},
	}, nil)

	if err != nil {
		logger.Errorw("Error while sending message to Kafka", zap.Error(err))
	} else {
		logger.Debug("Message sent to Kafka")
	}

	return nil
}

func (k KafkaEventProvider) FireIncomingRequest(
	logger *zap.SugaredLogger,
	r *IncomingRequestEvent,
) error {
	logger.Debug(
		"Firing IncomingRequestEvent",
	)
	payload, err := json.Marshal(r)
	if err != nil {
		logger.Errorw(
			"Error while marshalling IncomingRequestEvent",
			err,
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
				Value: []byte(EventTypeIncomingRequest),
			},
		},
	}, nil)
	if err != nil {
		logger.Errorw("Error while sending message to Kafka", zap.Error(err))
	} else {
		logger.Debug("Message sent to Kafka")
	}

	return nil
}
