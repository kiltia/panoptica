package tokenizers

import "strings"

type WordTokenizer struct {
	lowercase bool
}

func NewWordTokenizer(lowercase bool) *WordTokenizer {
	return &WordTokenizer{lowercase: lowercase}
}

func (wt *WordTokenizer) Tokenize(text string) []string {
	if wt.lowercase {
		text = strings.ToLower(text)
	}
	return strings.Fields(text)
}

type NGramTokenizer struct {
	lowercase   bool
	minNGramLen int
	maxNGramLen int
	offset      int
}

func NewNGramTokenizer(
	lowercase bool,
	minNGramLen int,
	maxNGramLen int,
	offset int,
) *NGramTokenizer {
	return &NGramTokenizer{
		lowercase:   lowercase,
		minNGramLen: minNGramLen,
		maxNGramLen: maxNGramLen,
		offset:      offset,
	}
}

func (ngt *NGramTokenizer) Tokenize(text string) []string {
	if ngt.lowercase {
		text = strings.ToLower(text)
	}
	nGrams := make([]string, 0)
	for i := ngt.minNGramLen; i <= ngt.maxNGramLen; i++ {
		nGrams = append(nGrams, ngt.getTextNGram(text, i)...)
	}
	return nGrams
}

func (ngt *NGramTokenizer) getTextNGram(text string, n int) []string {
	nGrams := make([]string, 0)
	for j := 0; j+n <= len(text); j = j + ngt.offset {
		nGrams = append(nGrams, text[j:j+n])
	}
	return nGrams
}
