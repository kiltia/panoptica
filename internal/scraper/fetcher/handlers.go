package fetcher

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"crawler/pkg/dto"
	"crawler/pkg/log"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"go.uber.org/zap"
)

func OutgoingRequestHandler(
	tabCtx context.Context,
	wg *sync.WaitGroup,
	ev *fetch.EventRequestPaused,
) {
	defer wg.Done()
	log.S.Debug("Got RequestPaused event")
	c := chromedp.FromContext(tabCtx)
	cctx := cdp.WithExecutor(tabCtx, c.Target)

	for _, pattern := range requestBlacklist {
		if strings.Contains(ev.Request.URL, pattern) {
			log.S.Debug("URL in blacklist, request will be stopped")
			err := fetch.FailRequest(ev.RequestID, network.ErrorReasonBlockedByClient).
				Do(cctx)
			if err != nil {
				log.S.Debug("Failed to stop request", zap.Error(err))
			}
			return
		}
	}

	log.S.Debug("Continuing request")
	err := fetch.ContinueRequest(ev.RequestID).Do(cctx)
	if err != nil {
		log.S.Debug("Failed to continue request", zap.Error(err))
	}
}

func ResponseRecievedHandler(
	tabCtx context.Context,
	wg *sync.WaitGroup,
	ev network.EventResponseReceived,
	data *dto.FetcherResult,
) {
	defer wg.Done()
	log.S.Debug(
		"Got ResponseRecieved event",
	)

	if data.Redirects[len(data.Redirects)-1] == ev.Response.URL {
		log.S.Debug("Got response for last redirect")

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
	tabCtx context.Context,
	wg *sync.WaitGroup,
	ev network.EventRequestWillBeSent,
	data *dto.FetcherResult,
) {
	defer wg.Done()
	log.S.Debug(
		"Got RequestWillBeSent event",
	)

	if ev.RedirectResponse != nil {
		if ev.RedirectResponse.URL == data.Redirects[len(data.Redirects)-1] {
			data.Redirects = append(data.Redirects, ev.Request.URL)
			log.S.Debug(
				"Redirect chain updated",
			)
		}
	}
}
