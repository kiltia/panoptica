package internal

import (
	"encoding/json"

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
	EventTypeCrawlerResponse EventType = "crawler_response"
)

type CrawlerResponseEvent struct {
	RequestId uuid.UUID `json:"request_id"`
	Domain    string    `json:"domain"`
}

type IncomingRequestEvent struct {
	RequestId     uuid.UUID                 `json:"request_id"`
	Domain        string                    `json:"-"`
	Request       dto.ParseRequest          `json:"request"`
	ExecutionMode ExecutionMode             `json:"execution_mode"`
	HttpRespCh    chan *dto.CrawlerResponse `json:"-"`
	BypassLock    bool                      `json:"bypass_lock"`
}

type CrawlerRequestEvent struct {
	RequestId uuid.UUID `json:"request_id"`
	Domain    string    `json:"domain"`
}

func (r *CrawlerRequestEvent) AddExternalData(
	external *IncomingRequestEvent,
) {
	*r = CrawlerRequestEvent{
		RequestId: external.RequestId,
		Domain:    external.Domain,
	}
}

type BareEventProvider struct {
	Channels ChannelState
}

func (p BareEventProvider) FireCrawlerResponse(
	_ *zap.SugaredLogger,
	r *CrawlerResponseEvent,
) error {
	p.Channels.CrawlerResponses <- r
	return nil
}

func (p BareEventProvider) FireCrawlerRequest(
	_ *zap.SugaredLogger,
	r *CrawlerRequestEvent,
) error {
	p.Channels.CrawlerRequests <- r
	return nil
}

func (p BareEventProvider) FireIncomingRequest(
	_ *zap.SugaredLogger,
	r *IncomingRequestEvent,
) error {
	p.Channels.IncomingRequests <- r
	return nil
}

type KafkaEventProvider struct {
	Producer *kafka.Producer
	Consumer *kafka.Consumer
}

func (k KafkaEventProvider) FireCrawlerResponse(
	logger *zap.SugaredLogger,
	r *CrawlerResponseEvent,
) error {
	logger.Debug(
		"Firing CrawlerResponseEvent",
	)

	payload, err := json.Marshal(CrawlerResponseEvent{
		RequestId: r.RequestId,
		Domain:    r.Domain,
	})
	if err != nil {
		logger.Error(
			"Error while marshalling CrawlerResponseEvent",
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
				Value: []byte(EventTypeCrawlerResponse),
			},
		},
	}, nil)
	if err != nil {
		logger.Errorw("Error while sending message to Kafka", zap.Error(err))
		return err
	}

	return nil
}

func (k KafkaEventProvider) FireCrawlerRequest(
	logger *zap.SugaredLogger,
	r *CrawlerRequestEvent,
) error {
	logger.Debug(
		"Firing CrawlerRequestEvent",
	)
	payload, err := json.Marshal(r)
	if err != nil {
		logger.Errorw(
			"Error while marshalling CrawlerRequestEvent",
			zap.Error(err),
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
			zap.Error(err),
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
