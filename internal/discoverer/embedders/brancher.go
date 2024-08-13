package embedders

import (
	"fmt"
	"os"
	"path/filepath"

	"crawler/internal/discoverer/embedders/names"
)

type FeatureBrancher struct {
	Models []Embedder
}

func NewBrancherFromDir(dirpath string) (*FeatureBrancher, error) {
	embedderDirs, err := os.ReadDir(dirpath)
	if err != nil {
		return nil, err
	}
	models := make([]Embedder, 0)
	for _, embedderDir := range embedderDirs {
		embedderName := embedderDir.Name()
		configDirs, err := os.ReadDir(filepath.Join(dirpath, embedderName))
		if err != nil {
			return nil, err
		}
		for _, configDir := range configDirs {
			finalPath := filepath.Join(dirpath, embedderName, configDir.Name())
			embedder, err := Load(
				names.EmbedderName(embedderName),
				finalPath,
			)
			if err != nil {
				return nil, err
			}
			models = append(models, embedder)
		}
	}
	return &FeatureBrancher{Models: models}, nil
}

func (fb *FeatureBrancher) Fit(docs []string) error {
	for _, model := range fb.Models {
		err := model.Fit(docs)
		if err != nil {
			return err
		}
	}
	return nil
}

func (fb *FeatureBrancher) GetEmbedding(text string) ([]float64, error) {
	embeddings := make([]float64, 0)
	for _, model := range fb.Models {
		modelEmbedding, err := model.GetEmbedding(text)
		if err != nil {
			return nil, err
		}
		embeddings = append(embeddings, modelEmbedding...)
	}
	return embeddings, nil
}

func (fb *FeatureBrancher) GetName() names.EmbedderName {
	return names.EmbedderNameBrancher
}

func (fb *FeatureBrancher) Save(dirpath string) error {
	if _, err := os.Stat(dirpath); os.IsNotExist(err) {
		err = os.MkdirAll(dirpath, 0o700)
		if err != nil {
			return err
		}
	}

	for i, model := range fb.Models {
		modelsPath := filepath.Join(dirpath, string(model.GetName()))
		if _, err := os.Stat(modelsPath); os.IsNotExist(err) {
			err = os.MkdirAll(modelsPath, 0o700)
			if err != nil {
				return err
			}
		}

		err := model.Save(
			filepath.Join(modelsPath, fmt.Sprint(i)),
		)
		if err != nil {
			return err
		}
	}
	return nil
}
