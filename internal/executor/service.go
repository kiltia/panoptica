package executor

import (
	"context"

	ep "crawler/internal/executor/eventprocessing"
	"crawler/internal/executor/messaging"
	"crawler/pkg/errors"
	"crawler/pkg/executor"
	pkgscraper "crawler/pkg/scraper"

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
) (*pkgscraper.ScrapeResponse, error) {
	otelzap.Ctx(c).Debug("Handling new parse request")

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
	in *executor.WebVerifierRequest,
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

	if baseRequest.Mode == pkgscraper.ModeSimple {
		baseRequest.Mode = pkgscraper.ModeSimple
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

// func ConvertToSingleRequest(in *api.ExecutorRequest) *executor.ExecutorRequest {
// 	return &executor.ExecutorRequest{
// 		ScrapeRequest:    *scraper.ConvertToServiceRequest(in.Request),
// 		ExecutionMode:    executor.StrategySingle,
// 		Polite:           in.Polite,
// 		EnableCrawlDelay: in.EnableCrawlDelay,
// 		EnableDomainLock: in.EnableDomainLock,
// 		Debug:            in.Debug,
// 	}
// }

// func ConvertToWebVerifier(in *api.WebVerifierRequest) *executor.WebVerifierRequest {
// 	return &executor.WebVerifierRequest{
// 		ExecutorRequest: executor.ExecutorRequest{
// 			ScrapeRequest:    *scraper.ConvertToServiceRequest(in.Request),
// 			ExecutionMode:    executor.StrategyWV,
// 			Polite:           in.Polite,
// 			EnableCrawlDelay: in.EnableCrawlDelay,
// 			EnableDomainLock: in.EnableDomainLock,
// 			Debug:            in.Debug,
// 		},
// 		MaxUsefulUrls: int(in.MaxUsefulUrls),
// 		Depth:         int(in.Depth),
// 		StableURLs:    in.StableUrls,
// 	}
// }

// func ConvertToLLMRequest(in *api.LLMRequest) *executor.LLMExecutorRequest {
// 	return &executor.LLMExecutorRequest{
// 		BaseMapReduceRequest: executor.BaseMapReduceRequest{
// 			ExecutorRequest: executor.ExecutorRequest{
// 				ScrapeRequest:    *scraper.ConvertToServiceRequest(in.Request),
// 				ExecutionMode:    executor.StrategyLLM,
// 				Polite:           in.Polite,
// 				EnableCrawlDelay: in.EnableCrawlDelay,
// 				EnableDomainLock: in.EnableDomainLock,
// 				Debug:            in.Debug,
// 			},
// 			MaxUsefulUrls: int(in.MaxUsefulUrls),
// 			Depth:         int(in.Depth),
// 			StableURLs:    in.StableUrls,
// 		},
// 		LLMExecutionOptions: executor.LLMExecutionOptions{
// 			URLSelectionOptions:     executor.TaskOptions{},
// 			PageProcessingOptions:   executor.TaskOptions{},
// 			ResultProcessingOptions: executor.TaskOptions{},
// 			Model:                   in.Options.Model,
// 			GroupingStrategy:        executor.GroupingStrategy(in.Options.GroupingStrategy),
// 			ChunkSize: func() int {
// 				if in.Options.ChunkSize != nil {
// 					return int(*in.Options.ChunkSize)
// 				}
// 				return 0
// 			}(),
// 		},
// 	}
// }
