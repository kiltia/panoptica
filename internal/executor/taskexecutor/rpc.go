package taskexecutor

import (
	"context"
	"fmt"
	"sync"

	api "crawler/gen/protos/scraper"
	"crawler/internal/executor/config"
	"crawler/internal/scraper"
	pkgscraper "crawler/pkg/scraper"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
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

const (
	MaxRecvSize = 1024 * 1024 * 500
	MaxSendSize = 1024 * 1024 * 500
)

func (e *RPCExecutor) ExecuteRequest(
	ctx context.Context,
	addr string,
	request pkgscraper.ScrapeRequest,
) ([]byte, error) {
	r := scraper.ConvertScrapeRequestToProto(&request)
	client, err := e.getClient(addr)
	if err != nil {
		return nil, fmt.Errorf("getting RPC client: %w", err)
	}
	md := metadata.MD{
		"x-api-key": []string{request.Header.Get("x-api-key")},
	}
	resp, err := client.Parse(
		metadata.NewOutgoingContext(ctx, md),
		r,
		grpc.MaxCallRecvMsgSize(MaxRecvSize),
		grpc.MaxCallSendMsgSize(MaxSendSize),
	)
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
) (*pkgscraper.ScrapeResponse, error) {
	var resp api.ScrapeResponse
	if err := proto.Unmarshal(response, &resp); err != nil {
		return nil, fmt.Errorf("unmarshaling response: %w", err)
	}
	r := scraper.ConvertScrapeResponseFromProto(&resp)
	return r, nil
}
