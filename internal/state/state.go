package state

import (
	"crawler/internal/fetcher/client"
)

type appState struct {
	Fetcher client.FetcherClient
}

var AppState = appState{}
