package state

import (
	"crawler/internal/scraper/clickhouse"
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"

	"go.mongodb.org/mongo-driver/mongo"
)

var AppState struct {
	MongoClient      *mongo.Client
	ClickHouseClient *clickhouse.MetadataClient
	Fetcher          *fetcher.Fetcher
	Parser           *parser.Parser
}
