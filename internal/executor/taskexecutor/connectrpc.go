package taskexecutor

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	v1 "crawler/gen/protos/scraper/v1"
	"crawler/gen/protos/scraper/v1/v1connect"
	"crawler/internal/executor/config"
	"crawler/pkg/scraper"

	"connectrpc.com/connect"
	"github.com/jinzhu/copier"
)

type RPCExecutor struct {
	connMu  sync.Mutex
	conns   map[string]v1connect.ScraperServiceClient
	execCfg *config.ExecutorConfig
}

func NewRPCExecutor(
	execCfg *config.ExecutorConfig,
) *RPCExecutor {
	return &RPCExecutor{
		execCfg: execCfg,
		conns:   make(map[string]v1connect.ScraperServiceClient),
		connMu:  sync.Mutex{},
	}
}

func (e *RPCExecutor) getClient(addr string) v1connect.ScraperServiceClient {
	e.connMu.Lock()
	defer e.connMu.Unlock()

	if conn, ok := e.conns[addr]; ok {
		return conn
	}

	conn := v1connect.NewScraperServiceClient(http.DefaultClient, addr)

	e.conns[addr] = conn

	return conn
}

func (e *RPCExecutor) ExecuteRequest(
	ctx context.Context,
	addr string,
	request scraper.ScrapeRequest,
) (*scraper.ScrapeResponse, error) {
	var r v1.ScrapeRequest
	if err := copier.Copy(&r, request); err != nil {
		return nil, fmt.Errorf("copying data to RPC request: %w", err)
	}
	client := e.getClient(addr)
	resp, err := client.Parse(ctx, &connect.Request[v1.ScrapeRequest]{
		Msg: &r,
	})
	if err != nil {
		return nil, fmt.Errorf("calling RPC endpoint: %w", err)
	}
	var result scraper.ScrapeResponse
	if err := copier.CopyWithOption(&result, resp.Msg, copier.Option{DeepCopy: true, IgnoreEmpty: true}); err != nil {
		return nil, fmt.Errorf("copying data from RPC response: %w", err)
	}
	return &result, nil
}
