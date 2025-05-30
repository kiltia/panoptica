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
	var request dto.ParseRequest
	err := request.FromContext(c)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, map[string]any{
			"error":      "Failed to validate input parameters",
			"error_repr": err.Error(),
		})
		return
	}

	mode := internal.ExecutionMode(c.Query("mode"))
	polite := c.Query("polite") == "true"
	if mode == "" {
		mode = internal.StrategySingle
		zap.S().Debug(
			"Execution strategy was not provided, using default one",
		)
	}

	ch := make(chan *dto.CrawlerResponse)

	appState.Channels.IncomingRequests <- &internal.IncomingRequestEvent{
		Request:       request,
		HttpRespCh:    ch,
		RequestId:     uuid.New(),
		ExecutionMode: mode,
		BypassLock:    !polite,
	}
	zap.S().Debug("Request via HTTP is sent to channel")

	response := <-ch
	zap.S().Debug("Response is recieved by HTTP handler")

	if response == nil {
		c.JSON(
			http.StatusServiceUnavailable,
			map[string]string{"error": "Crawler executor request is timed out"},
		)
	} else {
		c.JSON(http.StatusOK, response.RawBody)
	}
}
