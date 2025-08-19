// Package discoverer contains functionality related to ML algorithms which
// are used to implement the "smart" mode.
package discoverer

import (
	"net/url"

	"crawler/internal/discoverer/embedders"
	"crawler/internal/discoverer/logreg"
	"crawler/pkg/urls"
	"crawler/pkg/util"
	ft "crawler/pkg/util/functools"
)

// Discoverer is a structure that implements the "smart" mode logic.
type Discoverer struct {
	pathFeatureExtractor embedders.Embedder
	textFeatureExtractor embedders.Embedder
	logisticRegression   *logreg.LogisticRegression
	usefulLinkThreshold  int
}

// New creates a new Discoverer instance.
func New(
	pathFeatureExtractor embedders.Embedder,
	textFeatureExtractor embedders.Embedder,
	logisticRegression *logreg.LogisticRegression,
	usefulLinkThreshold int,
) *Discoverer {
	return &Discoverer{
		pathFeatureExtractor: pathFeatureExtractor,
		textFeatureExtractor: textFeatureExtractor,
		logisticRegression:   logisticRegression,
		usefulLinkThreshold:  usefulLinkThreshold,
	}
}

// NewFromFile creates a new Discoverer instance from the given files.
func NewFromFile(
	pathFeatureExtractorPath string,
	textFeatureExtractorPath string,
	logisticRegressionPath string,
	logregThreshold float64,
	usefulLinkThreshold int,
) (*Discoverer, error) {
	pathFeatureExtractor, err := embedders.NewBrancherFromDir(
		pathFeatureExtractorPath,
	)
	if err != nil {
		return nil, err
	}
	textFeatureExtractor, err := embedders.NewBrancherFromDir(
		textFeatureExtractorPath,
	)
	if err != nil {
		return nil, err
	}
	logisticRegression, err := logreg.NewFromFile(
		logisticRegressionPath,
		logregThreshold,
	)
	if err != nil {
		return nil, err
	}
	return New(
		pathFeatureExtractor,
		textFeatureExtractor,
		logisticRegression,
		usefulLinkThreshold,
	), nil
}

func (d *Discoverer) getURLEmbedding(
	url urls.ScrapedURL,
) ([]float64, error) {
	embedding := make([]float64, 0)
	text, pathText, err := url.AsDiscovererInput()
	if err != nil {
		return nil, err
	}
	pathTextEmbedding, err := d.pathFeatureExtractor.GetEmbedding(
		pathText,
	)
	if err != nil {
		return nil, err
	}

	textEmbedding, err := d.textFeatureExtractor.GetEmbedding(text)
	if err != nil {
		return nil, err
	}

	embedding = append(embedding, pathTextEmbedding...)
	embedding = append(embedding, textEmbedding...)
	return embedding, nil
}

func (d *Discoverer) IsHeadlessNeeded(
	inputURLs []urls.ScrapedURL,
	hostURL *url.URL,
) (bool, error) {
	embeddings := make([][]float64, 0)
	for _, url := range inputURLs {
		if urls.IsUseful(url, *hostURL) {
			embedding, err := d.getURLEmbedding(url)
			if err != nil {
				return false, err
			}
			embeddings = append(embeddings, embedding)
		}
	}
	preds, err := d.logisticRegression.Predict(embeddings)
	if err != nil {
		return false, nil
	}

	usefulLinksNum := ft.Sum(preds)
	if usefulLinksNum <= d.usefulLinkThreshold {
		return true, nil
	}
	return false, nil
}

// Fit trains the logistic regression model.
//
// NOTE(sokunkov): Train of logistic regression doesn't
// very optimally and quick, so I wouldn't recommend
// using it just yet.
func (d *Discoverer) Fit(urls []urls.ScrapedURL, isUseful []bool) error {
	texts := make([]string, 0)
	pathTexts := make([]string, 0)
	for _, url := range urls {
		text, path, err := url.AsDiscovererInput()
		if err != nil {
			return err
		}
		texts = append(texts, text)
		pathTexts = append(pathTexts, path)
	}
	if err := d.textFeatureExtractor.Fit(texts); err != nil {
		return err
	}

	if err := d.pathFeatureExtractor.Fit(pathTexts); err != nil {
		return err
	}

	X := make([][]float64, 0)
	y := make([]float64, 0)
	for i, url := range urls {
		embedding, err := d.getURLEmbedding(url)
		if err != nil {
			return err
		}
		X = append(X, embedding)
		y = append(y, util.BoolToFloat(isUseful[i]))
	}

	return d.logisticRegression.Fit(X, y)
}

// Validate validates the logistic regression model.
func (d *Discoverer) Validate(
	urls []urls.ScrapedURL,
	isUseful []bool,
) error {
	X := make([][]float64, 0)
	y := make([]float64, 0)
	for i, url := range urls {
		embedding, err := d.getURLEmbedding(url)
		if err != nil {
			return err
		}
		X = append(X, embedding)
		y = append(y, util.BoolToFloat(isUseful[i]))
	}

	return d.logisticRegression.Validate(X, y)
}
