package state

import (
	"crawler/internal/scraper"
	"crawler/internal/scraper/parser"
	"crawler/pkg/middleware"

	"go.mongodb.org/mongo-driver/mongo"
)

var AppState struct {
	MongoClient      *mongo.Client
	ClickHouseClient middleware.MetadataProvider
	Fetcher          *scraper.Scraper
	Parser           *parser.Parser
}
