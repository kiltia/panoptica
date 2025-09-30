package executor

import (
	"context"

	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	"crawler/pkg/scraper"

	"github.com/google/uuid"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type ExecutorService struct {
	eventProcessor *ep.EventProcessor
}

func NewExecutorService(eventProcessor *ep.EventProcessor) *ExecutorService {
	return &ExecutorService{
		eventProcessor: eventProcessor,
	}
}

func (s *ExecutorService) GetSingleRequest(
	c context.Context,
	in *executor.ExecutorRequest,
) (*scraper.ScrapeResponse, error) {
	otelzap.Ctx(c).Debug("Handling new parse request")

	in.ExecutionMode = executor.StrategySingle

	r, err := s.submitAndWait(c, in)
	if err != nil {
		return nil, err
	}

	if r.Error != nil {
		return nil, r.Error
	}

	return &r.Responses[0], nil
}

func (s *ExecutorService) GetWebVerificationRequest(
	ctx context.Context,
	in *executor.WebVerificationRequest,
) (*executor.ExecutorResponse, error) {
	otelzap.S().
		Ctx(ctx).
		Debugw("Handling new WV scrape request", "request", in)

	in.ExecutionMode = executor.StrategyWV

	return s.submitAndWait(ctx, in)
}

func (s *ExecutorService) PostLLMRequest(
	ctx context.Context,
	in *executor.LLMExecutorRequest,
) (*executor.ExecutorResponse, error) {
	otelzap.Ctx(ctx).Debug("Handling new LLM scrape request")

	in.ExecutionMode = executor.StrategyLLM

	return s.submitAndWait(ctx, in)
}

func (s *ExecutorService) submitAndWait(
	c context.Context,
	request executor.Request,
) (*executor.ExecutorResponse, error) {
	callbackCh := make(chan executor.ExecutorResponse)

	baseRequest := request.GetBaseRequest()
	if baseRequest.Polite {
		baseRequest.EnableCrawlDelay = true
		baseRequest.EnableDomainLock = true
		baseRequest.SkipRobotsCheck = false
	}

	if baseRequest.Mode == scraper.Unspecified {
		baseRequest.Mode = scraper.SimpleMode
	}

	s.eventProcessor.Channels.IncomingRequests <- messaging.IncomingRequestEvent{
		Request:    request,
		CallbackCh: callbackCh,
		BaseEvent: messaging.BaseEvent{
			RequestID: uuid.New(),
		},
	}
	otelzap.Ctx(c).Debug("Request via HTTP is sent to channel")

	select {
	case r := <-callbackCh:
		return &r, nil
	case <-c.Done():
		err := errors.New(
			errors.ErrorTypeUnexpected,
			"handler context is done",
			errors.WithErrorCode(errors.ErrorCodeExecutorTimeout),
			errors.WithInner(c.Err()),
		)
		return &executor.ExecutorResponse{
			Error: err,
		}, nil
	}
}
