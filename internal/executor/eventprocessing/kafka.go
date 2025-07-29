package eventprocessing

import (
	"context"
	"fmt"

	"crawler/internal/executor/messaging"
	k "crawler/pkg/messaging/kafka"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"go.uber.org/zap"
)

func writeMessage[T any, M any](
	channel chan T,
	m *kafka.Message,
) error {
	event, _, err := k.DeserializeMessage[T, struct{}](
		*m,
	)
	if err != nil {
		return fmt.Errorf("parsing external request: %w", err)
	}

	channel <- event
	zap.S().Debug(
		"Kafka message sent to channel",
	)
	return nil
}

func routeMessage(
	eventType messaging.EventType,
	channelState *ChannelState,
	m *kafka.Message,
) error {
	switch eventType {
	case messaging.EventTypeIncomingRequest:
		err := writeMessage[messaging.IncomingRequestEvent, struct{}](
			channelState.IncomingRequests,
			m,
		)
		if err != nil {
			return err
		}
	case messaging.EventTypeScraperRequest:
		err := writeMessage[messaging.ScraperRequestEvent, struct{}](
			channelState.ScraperRequests,
			m,
		)
		if err != nil {
			return err
		}
	case messaging.EventTypeScraperResponse:
		err := writeMessage[messaging.ScraperResponseEvent, struct{}](
			channelState.ScraperResponses,
			m,
		)
		if err != nil {
			return err
		}
	default:
		zap.S().Warnw(
			"Unknown event type, message will be ignored",
			"event_type", string(eventType),
		)
	}
	return nil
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
				zap.S().Errorw(
					"reading Kafka message",
					"error", err,
				)
				break
			}
			zap.S().Debug(
				"Message received",
			)
			if len(m.Headers) < 2 {
				// Message will be ignored - no error to return
			} else {
				err := routeMessage(messaging.EventType(m.Headers[1].Value), channelState, m)
				if err != nil {
					zap.S().Errorw("routing Kafka message", "error", err)
				}
			}
		}
	}
}
