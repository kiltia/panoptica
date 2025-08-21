// Package kafka contains kafka-related logic.
package kafka

import (
	"encoding/json"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"go.uber.org/zap"
)

func parseMetadata[M any](
	msg kafka.Message,
) (M, error) {
	var metadata M
	m := map[string]string{}
	for _, header := range msg.Headers {
		m[header.Key] = string(header.Value)
	}

	bytes, err := json.Marshal(m)
	if err != nil {
		return metadata, err
	}

	err = json.Unmarshal(
		bytes,
		&metadata,
	)
	if err != nil {
		zap.S().Errorw(
			"Error while unmarshalling metadata",
			"error", err,
		)
		return metadata, err
	}

	return metadata, nil
}

func DeserializeMessage[T any, M any](
	msg kafka.Message,
) (T, M, error) {
	var msgBody T
	var metadata M
	metadata, err := parseMetadata[M](
		msg,
	)
	if err != nil {
		zap.S().Warnw(
			"Error while retrieving metadata",
			"error", err,
		)
	}
	err = json.Unmarshal(
		msg.Value,
		&msgBody,
	)
	if err != nil {
		zap.S().Errorw(
			"Error while unmarshalling message body",
			"error", err,
		)
		return msgBody, metadata, err
	}

	zap.S().Debug(
		"Message parsed successfully",
	)

	return msgBody, metadata, nil
}
