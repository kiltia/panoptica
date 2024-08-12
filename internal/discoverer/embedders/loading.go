package embedders

import (
	"fmt"

	"crawler/internal/discoverer/embedders/names"
	"crawler/internal/discoverer/embedders/tfidf"
)

func Load(name names.EmbedderName, path string) (Embedder, error) {
	switch name {
	case names.EmbedderNameTfidf:
		emb, err := tfidf.NewFromJSON(path)
		return emb, err
	case names.EmbedderNameBrancher:
		emb, err := NewBrancherFromDir(path)
		return emb, err
	default:
		return nil, fmt.Errorf("wrong embedder name: %s", name)
	}
}
