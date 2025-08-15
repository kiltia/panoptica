package state

import (
	"crawler/internal/scraper/fetcher"
	"crawler/internal/scraper/parser"
	"crawler/pkg/middleware"

	"go.mongodb.org/mongo-driver/mongo"
)

var AppState struct {
	MongoClient      *mongo.Client
	ClickHouseClient middleware.MetadataProvider
	Fetcher          *fetcher.Scraper
	Parser           *parser.Parser
}
