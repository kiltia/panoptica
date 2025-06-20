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
//	@param		request	query		dto.ExecutorRequest false	"Query params"
//
//	@success	200		{object}	dto.ScrapeResponse
//
//	@router		/parse [get]
func GetParse(c *gin.Context, channels *internal.ChannelState) {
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

	if request.Polite {
		request.EnableDomainLock = true
		request.EnableCrawlDelay = true
		request.SkipRobotsCheck = false
	}

	handlerCh := make(chan *dto.ScrapeResponse)

	channels.IncomingRequests <- &internal.IncomingRequestEvent{
		Request:   request,
		RespCh:    handlerCh,
		RequestId: uuid.New(),
	}
	zap.S().Debug("Request via HTTP is sent to channel")

	var responses []*dto.ScrapeResponse

	for response := range handlerCh {
		responses = append(responses, response)
		zap.S().Debug("Response is recieved by HTTP handler")
	}

	select {
	case <-c.Done():
		c.JSON(
			http.StatusServiceUnavailable,
			map[string]string{
				"error": "Crawler executor request is timed out",
			},
		)
		return
	default:
		if len(responses) == 1 {
			c.Set("resp", responses[0])
		} else {
			c.Set("resp", responses)
		}
		zap.S().Debug("Request is finished successfully")
	}
}
