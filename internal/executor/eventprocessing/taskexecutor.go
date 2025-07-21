package eventprocessing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"crawler/internal/discoverer"
	"crawler/internal/executor/config"
	"crawler/internal/executor/messaging"
	s "crawler/internal/executor/state"
	"crawler/pkg/models"
	"crawler/pkg/urls"

	"go.uber.org/zap"
	"resty.dev/v3"
)

type RestyExecutor struct {
	Client     *resty.Client
	Config     config.ExecutorConfig
	Discoverer *discoverer.Discoverer
}

func (e RestyExecutor) sendRequest(
	ctx context.Context,
	requestURL string,
	params map[string]string,
) (*resty.Response, error) {
	zap.S().Debugw(
		"Sending request through Resty executor",
		"request_url", requestURL,
		"params", params,
	)
	response, err := e.Client.R().
		SetHeader("Content-Type", "application/json").
		WithContext(ctx).
		SetQueryParams(params).
		Get(requestURL)
	if err != nil {
		zap.S().Errorw(
			"Error while sending request to Scraper via Resty executor",
			"error", err,
		)
		return nil, err
	}

	zap.S().Debug(
		"Got response from Scraper via Resty executor",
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
				s.CrawlingPrefix,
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
		params,
	)
	if err != nil {
		return false, err
	}
	response, err := parseResponse(rawResponse.Bytes())
	if err != nil {
		return false, err
	}

	if response.Error != nil && response.Error.HeadlessNeeded {
		zap.S().Debug("Response body requires headless")
		headlessNeeded = true
	} else {
		parsedUrl, err := urls.ParseRawURL(response.FinalUrl)
		if err != nil {
			zap.S().Error("Error while parsing url", "error", err)
			return false, err
		}
		headlessNeeded, err = e.Discoverer.IsHeadlessNeeded(
			response.Parsed.Urls,
			parsedUrl,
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
	r messaging.ScraperRequestEvent,
	body models.ScrapeRequest,
) ([]byte, error) {
	requestCtx, cancel := context.WithTimeout(ctx, e.Config.RequestTimeout)
	domain := r.Domain
	defer func() {
		err := state.ReleaseLock(
			requestCtx,
			domain,
			r.RequestID,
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
		return nil, err
	}

	strategy := body.HeadlessStrategy

	var headlessNeeded bool

	switch strategy {
	case models.HeadlessStrategyFalse:
		headlessNeeded = false

	case models.HeadlessStrategyTrue:
		headlessNeeded = true

	case models.HeadlessStrategySmart:
		<-time.After(r.SimpleWait * time.Second)
		headlessNeeded, err = e.testHeadless(ctx, params)
		if err != nil {
			return nil, err
		}
	default:
		headlessNeeded = false
	}

	var requestUrl string

	var waitTime time.Duration
	if headlessNeeded {
		requestUrl = e.Config.GetHeadlessAddress()
		params["headless_browser"] = "true"
		waitTime = r.HeadlessWait
	} else {
		requestUrl = e.Config.GetSimpleAddress()
		params["headless_browser"] = "false"
		waitTime = r.SimpleWait
	}

	<-time.After(waitTime * time.Second)
	rawResponse, err := e.sendRequest(
		requestCtx,
		requestUrl,
		params,
	)
	defer func() {
		err := rawResponse.Body.Close()
		if err != nil {
			zap.S().Error("Error while closing response body", "error", err)
		}
	}()
	if err != nil {
		return nil, err
	}

	bodyReader := rawResponse.Body
	var buf bytes.Buffer
	io.Copy(&buf, bodyReader)
	return buf.Bytes(), nil
}

func parseResponse(
	raw []byte,
) (*models.ScrapeResponse, error) {
	var result models.ScrapeResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		zap.S().Errorw("JSON unmarshal error", "error", err)
		return &models.ScrapeResponse{}, err
	}

	return &result, nil
}
