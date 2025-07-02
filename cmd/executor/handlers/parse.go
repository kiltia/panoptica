package handlers

import (
	"encoding/json"
	"net/http"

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

// Parse controller.
//
//	@summary	Fetch and parse website content
//	@tags		scraping
//	@accept		json
//
//	@produce	json
//
//	@param		request		query		models.ExecutorRequest		false	"Scraping parameters"
//	@param		llm_options	body		models.LLMExecutionOptions	false	"LLM parameters"
//
//	@success	200			{object}	models.ExecutorResponse
//
//	@router		/parse [post]
func GetParse(c *gin.Context, channels *ep.ChannelState) {
	zap.S().Info("Handling new parse request")
	var request models.ExecutorRequest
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

	handlerCh := make(chan models.ExecutorResponse)

	channels.IncomingRequests <- messaging.IncomingRequestEvent{
		Request:    request,
		CallbackCh: handlerCh,
		RequestID:  uuid.New(),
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
