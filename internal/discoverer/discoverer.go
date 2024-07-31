package discoverer

import (
	"crawler/internal/discoverer/embedders"
	"crawler/internal/discoverer/logreg"
	"crawler/internal/parser/contparser"
)

type Discoverer struct {
	linkFeatureExtractor embedders.Embedder
	textFeatureExtractor embedders.Embedder
	logisticRegression   *logreg.LogisticRegression
	usefulLinkThreshold  int
}

func (d *Discoverer) IsHeadlessNeed(
	urls []contparser.CrawledUrl,
	hostUrl string,
) (bool, error) {
	embeddings := make([][]float64, 0)
	for _, url := range urls {
		if url.IsUseful(hostUrl) {
			text, pathText := url.AsDiscovererInput()
			pathTextEmbedding, err := d.linkFeatureExtractor.GetEmbedding(
				pathText,
			)
			if err != nil {
				return false, err
			}

			textEmbedding, err := d.textFeatureExtractor.GetEmbedding(text)
			if err != nil {
				return false, err
			}

			embedding := make([]float64, 0)
			embedding = append(embedding, pathTextEmbedding...)
			embedding = append(embedding, textEmbedding...)
			embeddings = append(embeddings, embedding)
		}
	}
	preds, err := d.logisticRegression.Predict(embeddings)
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
