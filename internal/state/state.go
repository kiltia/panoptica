package state

import (
	"crawler/internal/cache/storage"
	"crawler/internal/crawler/client"
)

type appState struct {
	CacheClient storage.StorageClient
	Crawler     client.CrawlerClient
}

var AppState = appState{}
