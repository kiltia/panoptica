package state

import (
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/fetcher/cache"
	"crawler/internal/scraper/parser"
)

var AppState struct {
	MongoClient      *cache.MongoClient
	ClickHouseClient *clickhouse.ClickHouseClient
	Fetcher          *fetcher.Fetcher
	Parser           *parser.Parser
}
