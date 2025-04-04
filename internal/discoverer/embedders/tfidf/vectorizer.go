package tfidf

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"crawler/internal/discoverer/embedders/names"
	"crawler/internal/discoverer/tokenizers"
	"crawler/internal/scraper/util"
)

type TfidfVectorizer struct {
	tokenizer tokenizers.Tokenizer
	features  []string
	idf       []float64
}

func New(tokenizer tokenizers.Tokenizer) *TfidfVectorizer {
	return &TfidfVectorizer{
		tokenizer: tokenizer,
	}
}

func NewFromJSON(
	filepath string,
) (*TfidfVectorizer, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	var config TfidfVectorizerConfig
	if err := json.Unmarshal(content, &config); err != nil {
		return nil, err
	}
	tokenizer, err := tokenizers.Load(
		config.TokenizerName,
		[]byte(config.TokenizerParams),
	)
	if err != nil {
		return nil, err
	}
	return &TfidfVectorizer{
		tokenizer: tokenizer,
		features:  config.Features,
		idf:       config.Idf,
	}, nil
}

func (tfidf *TfidfVectorizer) Save(path string) error {
	tokenizerParams, err := json.Marshal(tfidf.tokenizer)
	if err != nil {
		return err
	}
	config := TfidfVectorizerConfig{
		Features:        tfidf.features,
		Idf:             tfidf.idf,
		TokenizerName:   tfidf.tokenizer.GetName(),
		TokenizerParams: util.JsonString(tokenizerParams),
	}
	content, err := json.Marshal(config)
	if err != nil {
		return err
	}
	fileExtension := filepath.Ext(path)
	if fileExtension == "" {
		path += ".json"
	}
	err = os.WriteFile(path, []byte(content), 0o755)
	return err
}

func (tfidf *TfidfVectorizer) Fit(docs []string) error {
	tokensArray := make([][]string, 0)
	wordsMap := make(map[string]bool)
	for _, doc := range docs {
		tokens := tfidf.tokenizer.Tokenize(doc)
		for _, token := range tokens {
			wordsMap[token] = true
		}
		tokensArray = append(tokensArray, tokens)
	}
	features, idf := calculateIDF(tokensArray)
	tfidf.features = features
	tfidf.idf = idf
	return nil
}

func (tfidf *TfidfVectorizer) GetEmbedding(text string) ([]float64, error) {
	if tfidf.idf != nil && tfidf.features != nil {
		vec := make([]float64, 0)
		tokens := tfidf.tokenizer.Tokenize(text)
		tf := calculateTF(tokens)
		for i := range len(tfidf.features) {
			vec = append(vec, tf[tfidf.features[i]]*tfidf.idf[i])
		}
		return l2Normalize(vec), nil
	} else {
		return nil, fmt.Errorf("need to train the model first")
	}
}

func (tfidf *TfidfVectorizer) GetName() names.EmbedderName {
	return names.EmbedderNameTfidf
}

// NOTE(sokunkov): This function using for debug
func (tfidf *TfidfVectorizer) GetFeatures() map[string]float64 {
	featuresMap := make(map[string]float64, 0)
	for i, feature := range tfidf.features {
		featuresMap[feature] = tfidf.idf[i]
	}
	return featuresMap
}
