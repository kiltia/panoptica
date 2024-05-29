package state

import (
	"crawler/internal/fetcher"
)

type appState struct {
	Fetcher *fetcher.Fetcher
}

var AppState = appState{}
