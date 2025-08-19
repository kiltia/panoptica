// Package handlers provides handler function for the Executor service.
package handlers

import (
	"strconv"

	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetSingleRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.ExecutorRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.ExecutorRequest) (*models.ExecutorResponse, error) {
		ctx := c.Request.Context()
		otelzap.Ctx(ctx).Debug("Handling new parse request")

		in.ExecutionMode = models.StrategySingle

		return submitAndWait(channels, c, in)
	}
}

func GetWebVerificationRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.WebVerificationRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.WebVerificationRequest) (*models.ExecutorResponse, error) {
		ctx := c.Request.Context()
		otelzap.S().
			Ctx(ctx).
			Debugw("Handling new WV parse request", "request", in)

		in.ExecutionMode = models.StrategyWV

		return submitAndWait(channels, c, in)
	}
}

func PostLLMRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.LLMExecutorRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.LLMExecutorRequest) (*models.ExecutorResponse, error) {
		ctx := c.Request.Context()
		otelzap.Ctx(ctx).Debug("Handling new parse request")

		// NOTE(nrydanov): Manually extract query parameters that tonic can't handle properly
		if maxUsefulUrlsStr := c.Query("max_useful_urls"); maxUsefulUrlsStr != "" {
			var err error
			if in.MaxUsefulUrls, err = strconv.Atoi(maxUsefulUrlsStr); err != nil ||
				in.MaxUsefulUrls < 1 {
				return nil, errors.New(
					errors.ErrorTypeBadRequest,
					"max_useful_urls must be a positive integer",
				)
			}
		}

		if depthStr := c.Query("depth"); depthStr != "" {
			var err error
			if in.Depth, err = strconv.Atoi(depthStr); err != nil ||
				in.Depth < 1 {
				return nil, errors.New(
					errors.ErrorTypeBadRequest,
					"depth must be a positive integer",
				)
			}
		}

		if stableStr := c.Query("stable_urls"); stableStr != "" {
			var err error
			if in.StableURLs, err = strconv.ParseBool(stableStr); err != nil {
				return nil, errors.New(
					errors.ErrorTypeBadRequest,
					"stable_urls must be a boolean",
				)
			}
		}

		in.ExecutionMode = models.StrategyLLM

		return submitAndWait(channels, c, in)
	}
}

func submitAndWait(
	channels *ep.ChannelState,
	c *gin.Context,
	request models.Request,
) (*models.ExecutorResponse, error) {
	ctx := c.Request.Context()
	handlerCh := make(chan models.ExecutorResponse)

	baseRequest := request.GetBaseRequest()
	if request.GetBaseRequest().Polite {
		baseRequest.EnableCrawlDelay = true
		baseRequest.EnableDomainLock = true
		baseRequest.SkipRobotsCheck = false
	}

	channels.IncomingRequests <- messaging.IncomingRequestEvent{
		Request:    request,
		CallbackCh: handlerCh,
		RequestID:  uuid.New(),
	}
	otelzap.Ctx(ctx).Debug("Request via HTTP is sent to channel")

	select {
	case r := <-handlerCh:
		return &r, nil
	case <-c.Done():
		return nil, errors.New(
			errors.ErrorTypeUnexpected,
			"Handler context has expired, request is timed out",
			errors.WithErrorCode(errors.ErrorCodeExecutorTimeout),
			nil,
		)
	}
}
