package handlers

import (
	"encoding/json"

	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func filterOutputFields(
	fields []string,
	resp models.ExecutorResponse,
) (map[string]any, error) {
	marshalled, err := json.Marshal(resp)
	if err != nil {
		return nil, err
	}
	var fullMap map[string]any
	if err := json.Unmarshal(marshalled, &fullMap); err != nil {
		return nil, err
	}
	mapResp := make(map[string]any)
	for _, field := range fields {
		if v, ok := fullMap[field]; ok {
			mapResp[field] = v
		}
	}
	return mapResp, nil
}

func GetParse(
	channels *ep.ChannelState,
) func(*gin.Context, *models.ExecutorRequest) (any, error) {
	return func(c *gin.Context, in *models.ExecutorRequest) (any, error) {
		zap.S().Info("Handling new parse request")

		if in.Parser == "" {
			in.Parser = models.ContentParserHtml
		}
		if in.Polite {
			in.EnableDomainLock = true
			in.EnableCrawlDelay = true
			in.SkipRobotsCheck = false
		}

		handlerCh := make(chan models.ExecutorResponse)

		channels.IncomingRequests <- messaging.IncomingRequestEvent{
			Request:    in,
			CallbackCh: handlerCh,
			RequestID:  uuid.New(),
		}
		zap.S().Debug("Request via HTTP is sent to channel")

		select {
		case r := <-handlerCh:
			zap.S().Debug("Response is recieved by HTTP handler")
			if r.Error != nil {
				return nil, r.Error
			}
			if in.Fields != nil {
				respMap, err := filterOutputFields(in.Fields, r)
				if err != nil {
					return nil, err
				}
				// NOTE(evgenymng): It's a shame we don't return models.ExecutorResponse,
				// the response schema will not appear in the OpenAPI spec.
				return respMap, nil
			} else {
				return r, nil
			}
		case <-c.Done():
			return nil, errors.NewExecutorTimeoutError(
				"Handler context has expired, request is timed out",
				nil,
			)
		}
	}
}
