package fetcher

import (
	"context"
	"net/http"
	"strings"

	"crawler/pkg/models"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

func OutgoingRequestHandler(
	tabCtx context.Context,
	logger *zap.SugaredLogger,
	ev *fetch.EventRequestPaused,
) {
	logger = logger.With("pending_url", ev.Request.URL)
	logger.Debug("Got RequestPaused event")
	c := chromedp.FromContext(tabCtx)
	cctx := cdp.WithExecutor(tabCtx, c.Target)

	for _, pattern := range requestBlacklist {
		if strings.Contains(ev.Request.URL, pattern) {
			logger.Debug("URL in blacklist, request will be stopped")
			err := fetch.FailRequest(ev.RequestID, network.ErrorReasonBlockedByClient).
				Do(cctx)
			if err != nil {
				logger.Debug("Failed to stop request", zap.Error(err))
			}
			return
		}
	}

	logger.Debug("Continuing request")
	err := fetch.ContinueRequest(ev.RequestID).Do(cctx)
	if err != nil {
		logger.Debug("Failed to continue request", zap.Error(err))
	}
}

func ResponseRecievedHandler(
	ev network.EventResponseReceived,
	logger *zap.SugaredLogger,
	data *models.FetcherResult,
) {
	if data.Redirects[len(data.Redirects)-1] == ev.Response.URL {
		logger.Debug("Got response for last redirect")

		networkHeaders := ev.Response.Headers
		respHeaders := http.Header{}
		for k, v := range networkHeaders {
			respHeaders.Add(k, v.(string))
		}
		data.StatusCode = int16(ev.Response.Status)
		data.ResponseSize = int64(ev.Response.EncodedDataLength)
		data.Headers = respHeaders
		data.Url = data.Redirects[len(data.Redirects)-1]
	}
}

func RequestWillBeSentHandler(
	ev network.EventRequestWillBeSent,
	logger *zap.SugaredLogger,
	data *models.FetcherResult,
) {
	if ev.RedirectResponse != nil {
		if ev.RedirectResponse.URL == data.Redirects[len(data.Redirects)-1] {
			data.Redirects = append(data.Redirects, ev.Request.URL)
			logger.Debug(
				"Redirect chain updated",
			)
		}
	}
}
