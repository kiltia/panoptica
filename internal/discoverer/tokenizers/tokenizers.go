package tokenizers

import "strings"

type WordTokenizer struct {
	Lowercase bool `json:"lowercase"`
}

func NewWordTokenizer(lowercase bool) *WordTokenizer {
	return &WordTokenizer{Lowercase: lowercase}
}

func (wt *WordTokenizer) Tokenize(text string) []string {
	if wt.Lowercase {
		text = strings.ToLower(text)
	}
	return strings.Fields(text)
}

func (wt *WordTokenizer) GetName() TokenizerName {
	return TokenizerNameWord
}

type NGramTokenizer struct {
	Lowercase   bool `json:"lowercase"`
	MinNGramLen int  `json:"min_n_gram_len"`
	MaxNGramLen int  `json:"max_n_gram_len"`
	Offset      int  `json:"offset"`
}

func NewNGramTokenizer(
	lowercase bool,
	minNGramLen int,
	maxNGramLen int,
	offset int,
) *NGramTokenizer {
	return &NGramTokenizer{
		Lowercase:   lowercase,
		MinNGramLen: minNGramLen,
		MaxNGramLen: maxNGramLen,
		Offset:      offset,
	}
}

func (ngt *NGramTokenizer) Tokenize(text string) []string {
	if ngt.Lowercase {
		text = strings.ToLower(text)
	}
	nGrams := make([]string, 0)
	for i := ngt.MinNGramLen; i <= ngt.MaxNGramLen; i++ {
		nGrams = append(nGrams, ngt.getTextNGram(text, i)...)
	}
	return nGrams
}

func (ngt *NGramTokenizer) getTextNGram(text string, n int) []string {
	nGrams := make([]string, 0)
	for j := 0; j+n <= len(text); j = j + ngt.Offset {
		nGrams = append(nGrams, text[j:j+n])
	}
	return nGrams
}

func (ngt *NGramTokenizer) GetName() TokenizerName {
	return TokenizerNameNGram
}
