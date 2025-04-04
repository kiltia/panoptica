package messaging

import (
	"encoding/json"

	"crawler/pkg/log"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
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
		log.S.Error(
			"Error while unmarshalling metadata",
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
		log.S.Warn(
			"Error while retrieving metadata",
		)
	}
	err = json.Unmarshal(
		msg.Value,
		&msgBody,
	)
	if err != nil {
		log.S.Error(
			"Error while unmarshalling message body",
		)
		return msgBody, metadata, err
	}

	log.S.Debug(
		"Message parsed successfully",
	)

	return msgBody, metadata, nil
}
