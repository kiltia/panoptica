package tfidf

import (
	"crawler/internal/discoverer/tokenizers"
	"crawler/internal/scraper/util"
)

type TfidfVectorizerConfig struct {
	Features        []string                 `json:"features"`
	Idf             []float64                `json:"idf"`
	TokenizerName   tokenizers.TokenizerName `json:"tokenizer_name"`
	TokenizerParams util.JsonString          `json:"tokenizer_params"`
}
