package discoverer

import (
	"crawler/internal/discoverer/embedders"
	"crawler/internal/discoverer/logreg"
	"crawler/internal/parser/contparser"
	"path/filepath"
)

type Discoverer struct {
	PathFeatureExtractor embedders.Embedder
	TextFeatureExtractor embedders.Embedder
	LogisticRegression   *logreg.LogisticRegression
	usefulLinkThreshold  int
}

func NewFromFile(dirpath string) (*Discoverer, error) {
	pathFeatureExtractor, err := embedders.NewBrancherFromDir(
		filepath.Join(dirpath, "path"),
	)
	if err != nil {
		return nil, err
	}
	textFeatureExtractor, err := embedders.NewBrancherFromDir(
		filepath.Join(dirpath, "text"),
	)
	if err != nil {
		return nil, err
	}
	logisticRegression, err := logreg.NewFromFile(
		filepath.Join(dirpath, "logreg.txt"),
		0.4,
	)
	if err != nil {
		return nil, err
	}
	return &Discoverer{
		PathFeatureExtractor: pathFeatureExtractor,
		TextFeatureExtractor: textFeatureExtractor,
		LogisticRegression:   logisticRegression,
		usefulLinkThreshold:  3,
	}, nil
}

func (d *Discoverer) IsHeadlessNeed(
	urls []contparser.CrawledUrl,
	hostUrl string,
) (bool, error) {
	embeddings := make([][]float64, 0)
	for _, url := range urls {
		if url.IsUseful(hostUrl) {
			text, pathText := url.AsDiscovererInput()
			pathTextEmbedding, err := d.PathFeatureExtractor.GetEmbedding(
				pathText,
			)
			if err != nil {
				return false, err
			}

			textEmbedding, err := d.TextFeatureExtractor.GetEmbedding(text)
			if err != nil {
				return false, err
			}

			embedding := make([]float64, 0)
			embedding = append(embedding, pathTextEmbedding...)
			embedding = append(embedding, textEmbedding...)
			embeddings = append(embeddings, embedding)
		}
	}
	preds, err := d.LogisticRegression.Predict(embeddings)
	if err != nil {
		return false, nil
	}

	usefulLinksNum := 0
	for _, pred := range preds {
		usefulLinksNum += pred
	}
	if usefulLinksNum >= d.usefulLinkThreshold {
		return true, nil
	}
	return false, nil
}
