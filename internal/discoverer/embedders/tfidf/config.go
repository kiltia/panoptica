package tfidf

import (
	"crawler/internal/discoverer/tokenizers"
	"crawler/pkg/util"
)

type TfidfVectorizerConfig struct {
	Features        []string                 `json:"features"`
	Idf             []float64                `json:"idf"`
	TokenizerName   tokenizers.TokenizerName `json:"tokenizer_name"`
	TokenizerParams util.JSONString          `json:"tokenizer_params"`
}
