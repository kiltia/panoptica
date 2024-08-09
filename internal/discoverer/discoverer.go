package discoverer

import (
	"crawler/internal/discoverer/embedders"
	"crawler/internal/discoverer/logreg"
	"crawler/internal/parser/contparser"
	"crawler/internal/util"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type discovererConfig struct {
	PathFeatureExtractorPath string `json:"path_feature_extractor_path"`
	TextFeatureExtractorPath string `json:"text_feature_extractor_path"`
	LogisticRegressionPath   string `json:"logistic_regression_path"`
}

type Discoverer struct {
	pathFeatureExtractor embedders.Embedder
	textFeatureExtractor embedders.Embedder
	logisticRegression   *logreg.LogisticRegression
	usefulLinkThreshold  int
}

func New(
	pathFeatureExtractor embedders.Embedder,
	textFeatureExtractor embedders.Embedder,
	logisticRegression *logreg.LogisticRegression,
	usefulLinkThreshold int,
) Discoverer {
	return Discoverer{
		pathFeatureExtractor: pathFeatureExtractor,
		textFeatureExtractor: textFeatureExtractor,
		logisticRegression:   logisticRegression,
		usefulLinkThreshold:  usefulLinkThreshold,
	}
}

func NewFromFile(
	dirpath string,
	configFilePath string,
	logregThreshold float64,
	usefulLinkThreshold int,
) (*Discoverer, error) {
	content, err := os.ReadFile(filepath.Join(dirpath, configFilePath))
	if err != nil {
		return nil, err
	}
	var config discovererConfig
	if err := json.Unmarshal(content, &config); err != nil {
		return nil, err
	}
	pathFeatureExtractor, err := embedders.NewBrancherFromDir(
		filepath.Join(dirpath, config.PathFeatureExtractorPath),
	)
	if err != nil {
		return nil, err
	}
	textFeatureExtractor, err := embedders.NewBrancherFromDir(
		filepath.Join(dirpath, config.TextFeatureExtractorPath),
	)
	if err != nil {
		return nil, err
	}
	logisticRegression, err := logreg.NewFromFile(
		filepath.Join(dirpath, config.LogisticRegressionPath),
		logregThreshold,
	)
	if err != nil {
		return nil, err
	}
	return &Discoverer{
		pathFeatureExtractor: pathFeatureExtractor,
		textFeatureExtractor: textFeatureExtractor,
		logisticRegression:   logisticRegression,
		usefulLinkThreshold:  usefulLinkThreshold,
	}, nil
}

func (d *Discoverer) getUrlEmbedding(
	url contparser.CrawledUrl,
) ([]float64, error) {
	embedding := make([]float64, 0)
	text, pathText := url.AsDiscovererInput()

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

func (d *Discoverer) IsHeadlessNeed(
	urls []contparser.CrawledUrl,
	hostUrl string,
) (bool, error) {
	embeddings := make([][]float64, 0)
	for _, url := range urls {
		if url.IsUseful(hostUrl) {
			embedding, err := d.getUrlEmbedding(url)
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

	usefulLinksNum := 0
	for _, pred := range preds {
		usefulLinksNum += pred
	}
	fmt.Println(usefulLinksNum)
	if usefulLinksNum <= d.usefulLinkThreshold {
		return true, nil
	}
	return false, nil
}

// NOTE(sokunkov): Logistic regression doesn't train
// very optimally and quickly, so I wouldn't recommend
// using it just yet.
func (d *Discoverer) Fit(urls []contparser.CrawledUrl, isUseful []bool) error {
	texts := make([]string, 0)
	pathTexts := make([]string, 0)
	for _, url := range urls {
		text, path := url.AsDiscovererInput()
		texts = append(texts, text)
		pathTexts = append(pathTexts, path)
	}
	err := d.textFeatureExtractor.Fit(texts)
	if err != nil {
		return err
	}

	err = d.pathFeatureExtractor.Fit(pathTexts)
	if err != nil {
		return err
	}

	X := make([][]float64, 0)
	y := make([]float64, 0)
	for i, url := range urls {
		embedding, err := d.getUrlEmbedding(url)
		if err != nil {
			return err
		}
		X = append(X, embedding)
		y = append(y, util.BoolToFloat(isUseful[i]))
	}

	return d.logisticRegression.Fit(X, y)
}

func (d *Discoverer) Validate(
	urls []contparser.CrawledUrl,
	isUseful []bool,
) error {
	X := make([][]float64, 0)
	y := make([]float64, 0)
	for i, url := range urls {
		embedding, err := d.getUrlEmbedding(url)
		if err != nil {
			return err
		}
		X = append(X, embedding)
		y = append(y, util.BoolToFloat(isUseful[i]))
	}

	return d.logisticRegression.Validate(X, y)
}
