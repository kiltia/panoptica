package internal

import (
	"context"
	"fmt"
	"time"

	"crawler/internal/discoverer"
	"crawler/internal/executor/config"
	s "crawler/internal/executor/state"
	"crawler/pkg/dto"
	"crawler/pkg/enum"

	"go.uber.org/zap"
	"resty.dev/v3"
)

type RestyExecutor struct {
	Client     *resty.Client
	Config     config.CrawlerConfig
	Discoverer *discoverer.Discoverer
}

func (e RestyExecutor) sendRequest(
	ctx context.Context,
	requestUrl string,
	timeout time.Duration,
	params map[string]string,
) (*resty.Response, error) {
	zap.S().Debugw(
		"Sending request through Resty executor",
		"request_url", requestUrl,
		"params", params,
	)
	response, err := e.Client.R().
		SetHeader("Content-Type", "application/json").
		WithContext(ctx).
		SetQueryParams(params).
		SetTimeout(timeout).
		Get(requestUrl)
	if err != nil {
		zap.S().Errorw(
			"Error while sending request to Crawler via Resty executor",
			"error", err,
		)
		return nil, err
	}

	zap.S().Debug(
		"Got response from Crawler via Resty executor",
	)

	return response, nil
}

func startHeartbeat(
	requestCtx context.Context,
	state RequestStateProvider,
	domain string,
) {
	for {
		select {
		case <-requestCtx.Done():
			return
		case <-time.After(config.C.Redis.HeartbeatInterval):
			key := fmt.Sprintf(
				"%s:%s:%s",
				s.RedisPrefix,
				domain,
				s.RedisInProgressPostfix,
			)
			err := state.Heartbeat(requestCtx, key)
			if err != nil {
				zap.S().Error("Error while sending heartbeat", "error", err)
			}
		}
	}
}

func (e RestyExecutor) testHeadless(
	ctx context.Context,
	params map[string]string,
) (bool, error) {
	headlessNeeded := false

	params["headless_browser"] = "false"
	rawResponse, err := e.sendRequest(
		ctx,
		e.Config.GetSimpleAddress(),
		e.Config.SimpleTimeout,
		params,
	)
	if err != nil {
		return false, err
	}
	response, err := parseResponse(rawResponse.Bytes())
	if err != nil {
		return false, err
	}

	if response.PartialBody.Error.NeedHeadless {
		zap.S().Debug("Response body requires headless")
		headlessNeeded = true
	} else {
		headlessNeeded, err = e.Discoverer.IsHeadlessNeeded(
			response.PartialBody.Parsed.Urls,
			response.PartialBody.FinalUrl,
		)
		if err != nil {
			zap.S().Error("Error while checking headless needed", "error", err)
			return false, err
		}
	}
	return headlessNeeded, nil
}

func (e RestyExecutor) PerformRequest(
	state RequestStateProvider,
	ctx context.Context,
	r *ScraperRequestEvent,
	body dto.ParseRequest,
) (dto.ScraperResponse, error) {
	requestCtx, cancel := context.WithTimeout(ctx, e.Config.RequestTimeout)
	domain := r.Domain
	var resp dto.ScraperResponse
	defer func() {
		err := state.ReleaseLock(
			requestCtx,
			domain,
			r.RequestId,
		)
		if err != nil {
			zap.S().Error("Error while releasing lock", "error", err)
		}
		cancel()
	}()

	go startHeartbeat(
		requestCtx,
		state,
		domain,
	)

	params, err := body.ToQueryParams()
	if err != nil {
		zap.S().Error("Failed to marshal request", "error", err)
		return resp, err
	}

	strategy := body.HeadlessStrategy

	var headlessNeeded bool

	switch strategy {
	case enum.HeadlessStrategyFalse:
		headlessNeeded = false

	case enum.HeadlessStrategyTrue:
		headlessNeeded = true

	case enum.HeadlessStrategySmart:
		headlessNeeded, err = e.testHeadless(ctx, params)
		if err != nil {
			return resp, err
		}
	default:
		headlessNeeded = false
	}

	var requestUrl string
	var timeout time.Duration

	if headlessNeeded {
		requestUrl = e.Config.GetHeadlessAddress()
		params["headless_browser"] = "true"
		timeout = e.Config.HeadlessTimeout
	} else {
		requestUrl = e.Config.GetSimpleAddress()
		params["headless_browser"] = "false"
		timeout = e.Config.SimpleTimeout
	}

	rawResponse, err := e.sendRequest(
		requestCtx,
		requestUrl,
		timeout,
		params,
	)
	if err != nil {
		return resp, err
	}
	return parseResponse(rawResponse.Bytes())
}
