package state

import (
	"crawler/internal/fetcher"
	"crawler/internal/fetcher/cache"
	"crawler/internal/parser"
)

var AppState struct {
	MongoClient *cache.MongoClient
	Fetcher     *fetcher.Fetcher
	Parser      *parser.Parser
}
