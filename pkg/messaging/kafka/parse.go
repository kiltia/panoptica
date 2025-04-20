package messaging

import (
	"encoding/json"

	"crawler/pkg/log"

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
		log.S.Errorw(
			"Error while unmarshalling metadata",
			zap.Error(err),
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
		log.S.Warnw(
			"Error while retrieving metadata",
			zap.Error(err),
		)
	}
	err = json.Unmarshal(
		msg.Value,
		&msgBody,
	)
	if err != nil {
		log.S.Errorw(
			"Error while unmarshalling message body",
			zap.Error(err),
		)
		return msgBody, metadata, err
	}

	log.S.Debug(
		"Message parsed successfully",
	)

	return msgBody, metadata, nil
}
