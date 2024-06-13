package state

import (
	"crawler/internal/cache"
	"crawler/internal/fetcher"
	"crawler/internal/parser"
)

type appState struct {
	Fetcher     *fetcher.Fetcher
	Parser      *parser.Parser
	MongoClient *cache.MongoClient
}

var AppState = appState{}
