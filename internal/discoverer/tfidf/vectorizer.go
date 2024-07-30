package tfidf

import (
	"crawler/internal/discoverer/tokenizers"
	"crawler/internal/util"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type TfidfVectorizer struct {
	tokenizer tokenizers.Tokenizer
	features  []string
	idf       []float64
}

func New(docs []string, tokenizer tokenizers.Tokenizer) *TfidfVectorizer {
	tokensArray := [][]string{}
	wordsMap := make(map[string]bool)
	for _, doc := range docs {
		tokens := tokenizer.Tokenize(doc)
		for _, token := range tokens {
			wordsMap[token] = true
		}
		tokensArray = append(tokensArray, tokens)
	}
	features, idf := calculateIDF(tokensArray)
	return &TfidfVectorizer{
		tokenizer: tokenizer,
		features:  features,
		idf:       idf,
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
		idf:       config.IDF,
	}, nil
}

func (tfidf *TfidfVectorizer) SaveToJSON(filepath string) error {
	tokenizerParams, err := json.Marshal(tfidf.tokenizer)
	if err != nil {
		return err
	}
	config := TfidfVectorizerConfig{
		Features:        tfidf.features,
		IDF:             tfidf.idf,
		TokenizerName:   tfidf.tokenizer.GetName(),
		TokenizerParams: util.JsonString(tokenizerParams),
	}
	content, err := json.Marshal(config)
	if err != nil {
		return err
	}
	err = os.WriteFile(filepath, []byte(content), 0644)
	return err
}

func (tfidf *TfidfVectorizer) SaveToFile(filepath string) error {
	wordsStr := strings.Join(tfidf.features, " ")
	idfStrArray := []string{}
	for _, num := range tfidf.idf {
		idfStrArray = append(idfStrArray, fmt.Sprintf("%f", num))
	}
	idfStr := strings.Join(idfStrArray, " ")
	content := wordsStr + "\n" + idfStr
	err := os.WriteFile(filepath, []byte(content), 0644)
	return err
}

func (tfidf *TfidfVectorizer) GetEmbedding(text string) []float64 {
	vec := make([]float64, 0)
	tokens := tfidf.tokenizer.Tokenize(text)
	tf := calculateTF(tokens)
	for i := range len(tfidf.features) {
		vec = append(vec, tf[tfidf.features[i]]*tfidf.idf[i])
	}
	return l2Normalize(vec)
}

// NOTE(sokunkov): This function using for debug
func (tfidf *TfidfVectorizer) GetFeatures() map[string]float64 {
	featuresMap := make(map[string]float64, 0)
	for i, feature := range tfidf.features {
		featuresMap[feature] = tfidf.idf[i]
	}
	return featuresMap
}
