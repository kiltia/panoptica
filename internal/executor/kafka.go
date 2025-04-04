package internal

import (
	"context"

	"crawler/pkg/log"
	k "crawler/pkg/messaging/kafka"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func writeMessage[T any, M any](
	channel chan *T,
	m *kafka.Message,
) error {
	event, _, err := k.DeserializeMessage[T, struct{}](
		*m,
	)
	if err != nil {
		log.S.Error(
			"Error while parsing external request",
		)
		return err
	}

	channel <- &event
	log.S.Debug(
		"Kafka message sent to channel",
	)
	return nil
}

func routeMessage(
	eventType EventType,
	channelState *ChannelState,
	m *kafka.Message,
) {
	switch eventType {
	case EventTypeIncomingRequest:
		err := writeMessage[IncomingRequestEvent, struct{}](
			channelState.IncomingRequests,
			m,
		)
		if err != nil {
			log.S.Error(
				"Error while writing Kafka message to channel",
			)
		}
	case EventTypeCrawlerRequest:
		err := writeMessage[CrawlerRequestEvent, struct{}](
			channelState.CrawlerRequests,
			m,
		)
		if err != nil {
			log.S.Error(
				"Error while writing Kafka message to channel",
			)
		}
	case EventTypeCrawlerResponse:
		err := writeMessage[CrawlerResponseEvent, struct{}](
			channelState.CrawlerResponses,
			m,
		)
		if err != nil {
			log.S.Error(
				"Error while writing Kafka message to channel",
			)
		}
	default:
		log.S.Warn(
			"Unknown event type, message will be ignored",
		)
	}
}

func KafkaReader(
	ctx context.Context,
	channelState *ChannelState,
	c *kafka.Consumer,
) {
	log.S.Debug("Starting Kafka reader")
	for {
		select {
		case <-ctx.Done():
			return
		default:
			log.S.Debug(
				"Waiting for message",
			)
			m, err := c.ReadMessage(
				-1,
			)
			if err != nil {
				log.S.Debug(
					"Error while reading message",
				)
				break
			}
			log.S.Debug(
				"Message received",
			)
			if len(m.Headers) < 2 {
				log.S.Error(
					"Kafka message hasn't required headers, it will be ignored",
				)
			} else {
				routeMessage(EventType(m.Headers[1].Value), channelState, m)
			}
		}
	}
}
