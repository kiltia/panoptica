package tokenizers

import (
	"fmt"

	"github.com/goccy/go-json"
)

type Tokenizer interface {
	Tokenize(text string) []string
	GetName() TokenizerName
}

func Load(name TokenizerName, params []byte) (Tokenizer, error) {
	var jsonString string
	if err := json.Unmarshal(params, &jsonString); err != nil {
		return nil, err
	}
	switch name {
	case TokenizerNameWord:
		var tokenizer WordTokenizer
		if err := json.Unmarshal([]byte(jsonString), &tokenizer); err != nil {
			return nil, err
		}
		return &tokenizer, nil
	case TokenizerNameNGram:
		var tokenizer NGramTokenizer
		if err := json.Unmarshal([]byte(jsonString), &tokenizer); err != nil {
			return nil, err
		}
		return &tokenizer, nil
	default:
		return nil, fmt.Errorf("wrong tokenizer name: %s", name)
	}
}
