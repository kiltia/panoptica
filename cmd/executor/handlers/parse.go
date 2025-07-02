package handlers

import (
	"encoding/json"
	"net/http"

	ep "crawler/internal/executor/eventprocessor"
	"crawler/internal/executor/messaging"
	"crawler/pkg/dto"
	"crawler/pkg/errors"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func filterOutputFields(
	fields []string,
	resp dto.ExecutorResponse,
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

// Parse controller.
//
//	@summary	Fetch and parse website content
//	@tags		scraping
//	@accept		json
//
//	@produce	json
//
//	@param		request		query		dto.ExecutorRequest		false	"Scraping parameters"
//	@param		llm_options	body		dto.LLMExecutionOptions	false	"LLM parameters"
//
//	@success	200			{object}	dto.ExecutorResponse
//
//	@router		/parse [post]
func GetParse(c *gin.Context, channels *ep.ChannelState) {
	zap.S().Info("Handling new parse request")
	var request dto.ExecutorRequest
	err := request.FromContext(c)
	zap.S().Debugw("Request is parsed", "request", request)
	if err != nil {
		c.Set("resp", gin.H{
			"error":      "Failed to validate input parameters",
			"error_repr": err.Error(),
		})
		c.Set("status", http.StatusUnprocessableEntity)
		return
	}

	if request.Polite {
		request.EnableDomainLock = true
		request.EnableCrawlDelay = true
		request.SkipRobotsCheck = false
	}

	handlerCh := make(chan dto.ExecutorResponse)

	channels.IncomingRequests <- messaging.IncomingRequestEvent{
		Request:    request,
		CallbackCh: handlerCh,
		RequestId:  uuid.New(),
	}
	zap.S().Debug("Request via HTTP is sent to channel")

	select {
	case r := <-handlerCh:
		zap.S().Debug("Response is recieved by HTTP handler")
		if r.Error != nil {
			c.Set("status", http.StatusInternalServerError)
			c.Set("resp", r.Error)
		} else {
			if request.Fields != nil {
				respMap, err := filterOutputFields(request.Fields, r)
				if err != nil {
					c.Set("status", http.StatusInternalServerError)
					c.Set("resp", err)
				} else {
					c.Set("resp", respMap)
				}
			} else {
				c.Set("resp", r)
			}
		}
	case <-c.Done():
		c.Set(
			"resp",
			errors.NewExecutorTimeoutError(
				"Handler context is done, request is timed out",
				nil,
			),
		)
		c.Set("status", http.StatusServiceUnavailable)
		return
	}
}
