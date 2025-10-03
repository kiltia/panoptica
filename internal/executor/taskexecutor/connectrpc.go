package taskexecutor

import (
	"context"
	"fmt"
	"sync"

	api "crawler/gen/protos/scraper"
	"crawler/internal/executor/config"
	"crawler/pkg/scraper"

	"github.com/jinzhu/copier"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/proto"
)

type RPCExecutor struct {
	connMu  sync.Mutex
	conns   map[string]api.ScraperServiceClient
	execCfg *config.ExecutorConfig
}

func NewRPCExecutor(
	execCfg *config.ExecutorConfig,
) *RPCExecutor {
	return &RPCExecutor{
		execCfg: execCfg,
		conns:   make(map[string]api.ScraperServiceClient),
		connMu:  sync.Mutex{},
	}
}

func (e *RPCExecutor) getClient(addr string) (api.ScraperServiceClient, error) {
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

	client := api.NewScraperServiceClient(c)

	e.conns[addr] = client

	return client, nil
}

func (e *RPCExecutor) ExecuteRequest(
	ctx context.Context,
	addr string,
	request scraper.ScrapeRequest,
) ([]byte, error) {
	var r api.ScrapeRequest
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
	encoded, err := proto.Marshal(resp)
	if err != nil {
		return nil, fmt.Errorf("marshaling response: %w", err)
	}
	return encoded, nil
}

func (e *RPCExecutor) DecodeResponse(
	ctx context.Context,
	response []byte,
) (*scraper.ScrapeResponse, error) {
	var resp api.ScrapeResponse
	if err := proto.Unmarshal(response, &resp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}
	var r scraper.ScrapeResponse
	if err := copier.Copy(&r, &resp); err != nil {
		return nil, fmt.Errorf("copying data from RPC response: %w", err)
	}
	return &r, nil
}
