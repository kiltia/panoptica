package state

import (
	"crawler/internal/scraper"
	"crawler/pkg/middleware"

	"go.mongodb.org/mongo-driver/mongo"
)

var AppState struct {
	MongoClient      *mongo.Client
	ClickHouseClient middleware.MetadataProvider
	Scraper          *scraper.Scraper
}
