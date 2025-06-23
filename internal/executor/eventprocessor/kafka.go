package eventprocessor

import (
	"context"

	"crawler/internal/executor/messaging"
	k "crawler/pkg/messaging/kafka"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"go.uber.org/zap"
)

func writeMessage[T any, M any](
	channel chan *T,
	m *kafka.Message,
) error {
	event, _, err := k.DeserializeMessage[T, struct{}](
		*m,
	)
	if err != nil {
		zap.S().Errorw(
			"Error while parsing external request",
			"error", err,
		)
		return err
	}

	channel <- &event
	zap.S().Debug(
		"Kafka message sent to channel",
	)
	return nil
}

func routeMessage(
	eventType messaging.EventType,
	channelState *ChannelState,
	m *kafka.Message,
) {
	switch eventType {
	case messaging.EventTypeIncomingRequest:
		err := writeMessage[messaging.IncomingRequestEvent, struct{}](
			channelState.IncomingRequests,
			m,
		)
		if err != nil {
			zap.S().Errorw(
				"Error while writing Kafka message to channel",
				"error", err,
			)
		}
	case messaging.EventTypeCrawlerRequest:
		err := writeMessage[messaging.ScraperRequestEvent, struct{}](
			channelState.CrawlerRequests,
			m,
		)
		if err != nil {
			zap.S().Errorw(
				"Error while writing Kafka message to channel",
				"error", err,
			)
		}
	case messaging.EventTypeScraperResponse:
		err := writeMessage[messaging.ScraperResponseEvent, struct{}](
			channelState.ScraperResponses,
			m,
		)
		if err != nil {
			zap.S().Errorw(
				"Error while writing Kafka message to channel",
				"error", err,
			)
		}
	default:
		zap.S().Warnw(
			"Unknown event type, message will be ignored",
			"event_type", string(eventType),
		)
	}
}

func KafkaReader(
	ctx context.Context,
	channelState *ChannelState,
	c *kafka.Consumer,
) {
	zap.S().Debug("Starting Kafka reader")
	for {
		select {
		case <-ctx.Done():
			return
		default:
			zap.S().Debug(
				"Waiting for message",
			)
			m, err := c.ReadMessage(
				-1,
			)
			if err != nil {
				zap.S().Debug(
					"Error while reading message",
				)
				break
			}
			zap.S().Debug(
				"Message received",
			)
			if len(m.Headers) < 2 {
				zap.S().Error(
					"Kafka message hasn't required headers, it will be ignored",
				)
			} else {
				routeMessage(messaging.EventType(m.Headers[1].Value), channelState, m)
			}
		}
	}
}
