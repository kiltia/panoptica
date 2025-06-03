package handlers

import (
	"net/http"

	internal "crawler/internal/executor"
	"crawler/pkg/dto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// Parse controller.
//
//	@summary	Fetch and parse website content
//	@tags		crawling
//	@accept		plain
//
//	@produce	json
//
//	@param		request	query		parse.ParseRequest false	"Query params"
//
//	@success	200		{object}	parse.ParseResponse
//
//	@router		/parse [get]
func GetParse(c *gin.Context, appState *internal.AppState) {
	var request dto.ExecutorRequest
	err := request.FromContext(c)
	zap.S().Debugw("Request is parsed", "request", request)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, map[string]any{
			"error":      "Failed to validate input parameters",
			"error_repr": err.Error(),
		})
		return
	}

	ch := make(chan *dto.ScraperResponse)

	appState.Channels.IncomingRequests <- &internal.IncomingRequestEvent{
		Request:   request,
		RespCh:    ch,
		RequestId: uuid.New(),
	}
	zap.S().Debug("Request via HTTP is sent to channel")

	var responses []*dto.ScraperResponse
	for response := range ch {
		responses = append(responses, response)
	}
	zap.S().Debug("Response is recieved by HTTP handler")

	if len(responses) == 0 {
		c.JSON(
			http.StatusServiceUnavailable,
			map[string]string{
				"error": "Crawler executor request is timed out",
			},
		)
	} else if len(responses) == 1 {
		c.JSON(http.StatusOK, responses[0].RawBody)
	} else {
		rawResponses := make([]map[string]any, len(responses))
		for i, response := range responses {
			if response != nil {
				rawResponses[i] = response.RawBody
			}
		}
		c.JSON(http.StatusOK, rawResponses)
	}
}
