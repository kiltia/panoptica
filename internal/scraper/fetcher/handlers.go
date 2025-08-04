package fetcher

import (
	"context"
	"strings"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func outgoingRequestHandler(
	ctx context.Context,
	tabCtx context.Context,
	ev *fetch.EventRequestPaused,
) {
	otelzap.Ctx(ctx).Debug("Got RequestPaused event")
	c := chromedp.FromContext(tabCtx)
	cctx := cdp.WithExecutor(tabCtx, c.Target)

	for _, pattern := range requestBlacklist {
		if strings.Contains(ev.Request.URL, pattern) {
			otelzap.Ctx(ctx).Debug("URL in blacklist, request will be stopped")
			err := fetch.FailRequest(ev.RequestID, network.ErrorReasonBlockedByClient).
				Do(cctx)
			if err != nil {
				otelzap.S().Ctx(ctx).Debugw("Stopping request", "error", err)
			}
			return
		}
	}

	otelzap.S().Ctx(ctx).Debugw("Continuing request")
	err := fetch.ContinueRequest(ev.RequestID).Do(cctx)
	if err != nil {
		otelzap.S().Ctx(ctx).Debugw("Continuing request", "error", err)
	}
}
