package tokenizers

type Tokenizer interface {
	Tokenize(text string) []string
}
