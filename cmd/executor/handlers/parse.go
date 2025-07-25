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
		zap.S().Info("Handling new parse request")

		handlerCh := make(chan models.ExecutorResponse)

		in.ExecutionMode = models.StrategySingle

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
			return &r, nil
		case <-c.Done():
			return nil, errors.NewExecutorTimeoutError(
				"Handler context has expired, request is timed out",
				nil,
			)
		}
	}
}

func GetWebVerificationRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.WebVerificationRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.WebVerificationRequest) (*models.ExecutorResponse, error) {
		zap.S().Infow("Handling new WV parse request", "request", in)

		handlerCh := make(chan models.ExecutorResponse)

		in.ExecutionMode = models.StrategyWV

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
			return &r, nil
		case <-c.Done():
			return nil, errors.NewExecutorTimeoutError(
				"Handler context has expired, request is timed out",
				nil,
			)
		}
	}
}

func PostLLMRequest(
	channels *ep.ChannelState,
) func(*gin.Context, *models.LLMExecutorRequest) (*models.ExecutorResponse, error) {
	return func(c *gin.Context, in *models.LLMExecutorRequest) (*models.ExecutorResponse, error) {
		zap.S().Info("Handling new parse request")

		handlerCh := make(chan models.ExecutorResponse)
		in.ExecutionMode = models.StrategyLLM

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
			return &r, nil
		case <-c.Done():
			return nil, errors.NewExecutorTimeoutError(
				"Handler context has expired, request is timed out",
				nil,
			)
		}
	}
}
