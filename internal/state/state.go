package state

import (
	"crawler/internal/fetcher"
	"crawler/internal/parser"
)

type appState struct {
	Fetcher *fetcher.Fetcher
	Parser  *parser.Parser
}

var AppState = appState{}
