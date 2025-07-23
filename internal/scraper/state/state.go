package state

import (
	"crawler/internal/cache"
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"
)

var AppState struct {
	MongoClient      *cache.MongoClient
	ClickHouseClient *clickhouse.MetadataClient
	Fetcher          *fetcher.Fetcher
	Parser           *parser.Parser
}
