package logreg

import (
	"fmt"
	"math"

	"github.com/cdipaolo/goml/base"
	"github.com/cdipaolo/goml/linear"
)

type LogisticRegression struct {
	model     *linear.Logistic
	threshold float64
}

func New(
	method base.OptimizationMethod,
	alpha float64,
	regularization float64,
	maxIterations int,
	threshold float64,
) *LogisticRegression {
	model := linear.NewLogistic(
		method,
		alpha,
		regularization,
		maxIterations,
		nil,
		nil,
	)
	return &LogisticRegression{
		model:     model,
		threshold: threshold,
	}
}

func NewFromFile(
	filepath string,
	threshold float64,
) (*LogisticRegression, error) {
	model := linear.NewLogistic("", 0, 0, 0, nil, nil)
	if err := model.RestoreFromFile(filepath); err != nil {
		return nil, err
	}
	return &LogisticRegression{model: model, threshold: threshold}, nil
}

func (ss *LogisticRegression) Fit(X [][]float64, y []float64) error {
	err := ss.model.UpdateTrainingSet(X, y)
	ss.model.Parameters = make([]float64, len(X[0])+1)
	if err != nil {
		return err
	}
	err = ss.model.Learn()
	return err
}

func (ss *LogisticRegression) PredictProbs(
	X [][]float64,
) ([]float64, error) {
	probs := make([]float64, 0)
	for _, x := range X {
		predict, err := ss.model.Predict(x)
		if err != nil {
			return nil, err
		}
		if math.IsNaN(predict[0]) {
			predict[0] = 0
		}
		probs = append(probs, predict[0])
	}
	return probs, nil
}

func (ss *LogisticRegression) Predict(
	X [][]float64,
) ([]int, error) {
	predicts := make([]int, 0)
	for _, x := range X {
		predict, err := ss.model.Predict(x)
		if err != nil {
			return nil, err
		}
		if predict[0] >= ss.threshold {
			predicts = append(predicts, 1)
		} else {
			predicts = append(predicts, 0)
		}
	}
	return predicts, nil
}

// NOTE(sokunkov):  This function using for debugging
func (ss *LogisticRegression) Validate(
	xTest [][]float64,
	yTest []float64,
) error {
	yPred, err := ss.Predict(xTest)
	if err != nil {
		return err
	}
	yTrue := make([]int, len(yTest))
	for i := range yTest {
		yTrue[i] = int(yTest[i])
	}
	fmt.Printf("Accuracy: %.6f\n", Accuracy(yTrue, yPred))
	fmt.Printf("Precision: %.6f\n", Precision(yTrue, yPred, 1))
	fmt.Printf("Recall: %.6f\n", Recall(yTrue, yPred, 1))
	fmt.Printf("F1-score: %.6f\n", F1(yTrue, yPred, 1))
	return nil
}

func (ss *LogisticRegression) SaveModel(outputPath string) error {
	err := ss.model.PersistToFile(outputPath)
	return err
}
