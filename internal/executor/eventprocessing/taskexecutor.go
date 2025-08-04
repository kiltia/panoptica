package eventprocessing

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/goccy/go-json"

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
	client     *resty.Client
	execCfg    *config.ExecutorConfig
	redisCfg   *config.RedisConfig
	discoverer *discoverer.Discoverer
}

func NewRestyExecutor(
	client *resty.Client,
	execCfg *config.ExecutorConfig,
	redisCfg *config.RedisConfig,
	discoverer *discoverer.Discoverer,
) *RestyExecutor {
	return &RestyExecutor{
		client:     client,
		execCfg:    execCfg,
		redisCfg:   redisCfg,
		discoverer: discoverer,
	}
}

func (e RestyExecutor) sendRequest(
	ctx context.Context,
	requestURL string,
	request resty.Request,
) (*resty.Response, error) {
	request.
		SetHeader("Content-Type", "application/json").
		SetDoNotParseResponse(true).
		WithContext(ctx)
	response, err := request.Get(requestURL)
	zap.S().
		Debugw("Got response for request through Resty executor", "status", response.StatusCode(), "url", requestURL)
	if err != nil {
		return nil, err
	}

	zap.S().Debug(
		"Got response from Scraper via Resty executor",
	)

	return response, nil
}

func startHeartbeat(
	requestCtx context.Context,
	cfg *config.RedisConfig,
	state RequestStateProvider,
	domain string,
) {
	for {
		select {
		case <-requestCtx.Done():
			return
		case <-time.After(cfg.HeartbeatInterval):
			key := fmt.Sprintf(
				"%s:%s:%s",
				s.CrawlingPrefix,
				domain,
				s.RedisInProgressPostfix,
			)
			err := state.Heartbeat(requestCtx, key)
			if err != nil {
				zap.S().Error("sending heartbeat", "error", err)
			}
		}
	}
}

func (e RestyExecutor) testHeadless(
	ctx context.Context,
	request resty.Request,
) (bool, error) {
	headlessNeeded := false

	request.SetQueryParam("headless_browser", "false")
	rawResponse, err := e.sendRequest(
		ctx,
		e.execCfg.GetSimpleAddress(),
		request,
	)
	if err != nil {
		return false, err
	}
	var buf bytes.Buffer
	_, err = io.Copy(&buf, rawResponse.Body)
	if err != nil {
		return false, err
	}
	response, err := parseResponse(buf.Bytes())
	if err != nil {
		return false, err
	}

	if response.Error != nil && response.Error.HeadlessNeeded {
		zap.S().Debug("Response body requires headless")
		headlessNeeded = true
	} else {
		parsedUrl, err := urls.ParseRawURL(response.FinalUrl)
		if err != nil {
			return false, err
		}
		headlessNeeded, err = e.discoverer.IsHeadlessNeeded(
			response.Parsed.Urls,
			parsedUrl,
		)
		if err != nil {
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
	requestCtx, cancel := context.WithTimeout(
		ctx,
		e.execCfg.RequestTimeout,
	)
	domain := r.Domain
	defer func() {
		err := state.ReleaseLock(
			requestCtx,
			domain,
			r.RequestID,
		)
		if err != nil {
			zap.S().Error("releasing lock", "error", err)
		}
		cancel()
	}()

	go startHeartbeat(
		requestCtx,
		e.redisCfg,
		state,
		domain,
	)

	request, err := body.AsRestyRequest(e.client)
	if err != nil {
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
		headlessNeeded, err = e.testHeadless(ctx, request)
		if err != nil {
			return nil, err
		}
	default:
		headlessNeeded = false
	}

	var requestUrl string

	var waitTime time.Duration
	if headlessNeeded {
		requestUrl = e.execCfg.GetHeadlessAddress()
		request.SetQueryParam("headless_browser", "true")
		waitTime = r.HeadlessWait
	} else {
		requestUrl = e.execCfg.GetSimpleAddress()
		request.SetQueryParam("headless_browser", "false")
		waitTime = r.SimpleWait
	}

	<-time.After(waitTime * time.Second)
	rawResponse, err := e.sendRequest(
		requestCtx,
		requestUrl,
		request,
	)
	if err != nil {
		return nil, err
	}
	if rawResponse.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf(
			"unexpected status code: %d",
			rawResponse.StatusCode(),
		)
	}
	defer func() {
		err := rawResponse.Body.Close()
		if err != nil {
			zap.S().Error("closing response body", "error", err)
		}
	}()

	bodyReader := rawResponse.Body
	var buf bytes.Buffer
	_, err = io.Copy(&buf, bodyReader)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func parseResponse(
	raw []byte,
) (*models.ScrapeResponse, error) {
	var result models.ScrapeResponse
	if err := json.Unmarshal(raw, &result); err != nil {
		return &models.ScrapeResponse{}, err
	}

	return &result, nil
}
