package embedders

type Embedder interface {
	GetEmbedding(text string) ([]float64, error)
	Save(filepath string) error
	Fit(docs []string) error
	GetName() string
}
