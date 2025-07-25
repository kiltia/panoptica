package fetcher

import (
	"context"
	"strings"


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
