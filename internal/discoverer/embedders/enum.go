package embedders

import (
	"crawler/internal/discoverer/embedders/tfidf"
	"fmt"
)

type EmbedderName string

const (
	EmbedderNameTfidf    EmbedderName = "tfidf"
	EmbedderNameBrancher EmbedderName = "brancher"
)

func Load(name EmbedderName, path string) (Embedder, error) {
	switch name {
	case EmbedderNameTfidf:
		emb, err := tfidf.NewFromJSON(path)
		return emb, err
	case EmbedderNameBrancher:
		emb, err := NewBrancherFromDir(path)
		return emb, err
	default:
		return nil, fmt.Errorf("wrong embedder name: %s", name)
	}
}
