package state

import (
	"crawler/internal/cache/storage"
)

type appState struct {
	CacheClient storage.StorageClient
}

var AppState = appState{}
