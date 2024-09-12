package state

import (
	"crawler/internal/clickhouse"
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/monitor"
	"crawler/internal/parser"
)

var AppState struct {
	MongoClient      *cache.MongoClient
	ClickHouseClient *clickhouse.ClickHouseClient
	Fetcher          *fetcher.Fetcher
	Parser           *parser.Parser
	LoadMonitor      *monitor.LoadMonitor
}
