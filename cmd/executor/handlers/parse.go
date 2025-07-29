package handlers

import (
	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func GetSingleRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.ExecutorRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.ExecutorRequest) (*models.ExecutorResponse, error) {
		zap.S().Debug("Handling new parse request")

		in.ExecutionMode = models.StrategySingle

		return submitAndWait(channels, c, in)
	}
}

func GetWebVerificationRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.WebVerificationRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.WebVerificationRequest) (*models.ExecutorResponse, error) {
		zap.S().Debugw("Handling new WV parse request", "request", in)

		in.ExecutionMode = models.StrategyWV

		return submitAndWait(channels, c, in)
	}
}

func PostLLMRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.LLMExecutorRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.LLMExecutorRequest) (*models.ExecutorResponse, error) {
		zap.S().Debug("Handling new parse request")

		in.ExecutionMode = models.StrategyLLM

		return submitAndWait(channels, c, in)
	}
}

func submitAndWait(
	channels *ep.ChannelState,
	c *gin.Context,
	request models.Request,
) (*models.ExecutorResponse, error) {
	handlerCh := make(chan models.ExecutorResponse)

	channels.IncomingRequests <- messaging.IncomingRequestEvent{
		Request:    request,
		CallbackCh: handlerCh,
		RequestID:  uuid.New(),
	}
	zap.S().Debug("Request via HTTP is sent to channel")

	select {
	case r := <-handlerCh:
		if r.Error != nil {
			return nil, r.Error
		}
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
