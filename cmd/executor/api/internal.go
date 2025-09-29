// Package api provides handler function for the Executor service.
package api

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

func GetSingleRequest(
	c context.Context,
	in *executor.ExecutorRequest,
	channels *ep.ChannelState,
) (*scraper.ScrapeResponse, error) {
	otelzap.Ctx(c).Debug("Handling new parse request")

	in.ExecutionMode = executor.StrategySingle

	r, err := submitAndWait(channels, c, in)
	if err != nil {
		return nil, err
	}

	if r.Error != nil {
		return nil, r.Error
	}

	return &r.Responses[0], nil
}

func GetWebVerificationRequest(
	ctx context.Context,
	in *executor.WebVerificationRequest,
	channels *ep.ChannelState,
) (*executor.ExecutorResponse, error) {
	otelzap.S().
		Ctx(ctx).
		Debugw("Handling new WV scrape request", "request", in)

	in.ExecutionMode = executor.StrategyWV

	return submitAndWait(channels, ctx, in)
}

func PostLLMRequest(
	ctx context.Context,
	in *executor.LLMExecutorRequest,
	channels *ep.ChannelState,
) (*executor.ExecutorResponse, error) {
	otelzap.Ctx(ctx).Debug("Handling new LLM scrape request")

	in.ExecutionMode = executor.StrategyLLM

	return submitAndWait(channels, ctx, in)
}

func submitAndWait(
	channels *ep.ChannelState,
	c context.Context,
	request executor.Request,
) (*executor.ExecutorResponse, error) {
	handlerCh := make(chan executor.ExecutorResponse)

	baseRequest := request.GetBaseRequest()
	if baseRequest.Polite {
		baseRequest.EnableCrawlDelay = true
		baseRequest.EnableDomainLock = true
		baseRequest.SkipRobotsCheck = false
	}

	if baseRequest.Mode == scraper.Unspecified {
		baseRequest.Mode = scraper.SimpleMode
	}

	channels.IncomingRequests <- messaging.IncomingRequestEvent{
		Request:    request,
		CallbackCh: handlerCh,
		RequestID:  uuid.New(),
	}
	otelzap.Ctx(c).Debug("Request via HTTP is sent to channel")

	select {
	case r := <-handlerCh:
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
