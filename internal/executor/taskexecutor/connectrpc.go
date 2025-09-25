package taskexecutor

import (
	"context"
	"fmt"
	"sync"

	v1 "crawler/gen/protos/scraper/v1"
	"crawler/internal/executor/config"
	"crawler/pkg/scraper"

	"github.com/jinzhu/copier"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type RPCExecutor struct {
	connMu  sync.Mutex
	conns   map[string]v1.ScraperServiceClient
	execCfg *config.ExecutorConfig
}

func NewRPCExecutor(
	execCfg *config.ExecutorConfig,
) *RPCExecutor {
	return &RPCExecutor{
		execCfg: execCfg,
		conns:   make(map[string]v1.ScraperServiceClient),
		connMu:  sync.Mutex{},
	}
}

func (e *RPCExecutor) getClient(addr string) (v1.ScraperServiceClient, error) {
	e.connMu.Lock()
	defer e.connMu.Unlock()

	if conn, ok := e.conns[addr]; ok {
		return conn, nil
	}

	c, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"round_robin"}`),
	)
	if err != nil {
		return nil, err
	}

	client := v1.NewScraperServiceClient(c)

	e.conns[addr] = client

	return client, nil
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
	client, err := e.getClient(addr)
	if err != nil {
		return nil, fmt.Errorf("getting RPC client: %w", err)
	}
	resp, err := client.Parse(ctx, &r)
	if err != nil {
		return nil, fmt.Errorf("calling RPC endpoint: %w", err)
	}
	var result scraper.ScrapeResponse
	if err := copier.CopyWithOption(&result, resp, copier.Option{DeepCopy: true, IgnoreEmpty: true}); err != nil {
		return nil, fmt.Errorf("copying data from RPC response: %w", err)
	}
	return &result, nil
}
