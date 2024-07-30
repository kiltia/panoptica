package main

import (
	"fmt"
	"math/rand"
	"slices"

	"crawler/internal/discoverer/tfidf"
	"crawler/internal/discoverer/tokenizers"

	"github.com/cdipaolo/goml/base"
	"github.com/cdipaolo/goml/linear"
)

type SmartStrategy struct {
	model     *linear.Logistic
	threshold float64
}

func NewSmartStrategy(
	method base.OptimizationMethod,
	alpha float64,
	regularization float64,
	maxIterations int,
	threshold float64,
) *SmartStrategy {
	model := linear.NewLogistic(
		method,
		alpha,
		regularization,
		maxIterations,
		nil,
		nil,
	)
	return &SmartStrategy{
		model:     model,
		threshold: threshold,
	}
}

func NewFromFile(filepath string, threshold float64) (*SmartStrategy, error) {
	model := linear.NewLogistic("", 0, 0, 0, nil, nil)
	err := model.RestoreFromFile(filepath)
	if err != nil {
		return nil, err
	}
	return &SmartStrategy{model: model, threshold: threshold}, nil
}

func (ss *SmartStrategy) Fit(X [][]float64, y []float64) error {
	err := ss.model.UpdateTrainingSet(X, y)
	ss.model.Parameters = make([]float64, len(X[0])+1)
	if err != nil {
		return err
	}
	err = ss.model.Learn()
	return err
}

func (ss *SmartStrategy) PredictProbs(
	X [][]float64,
) ([]float64, error) {
	probs := make([]float64, 0)
	for _, x := range X {
		predict, err := ss.model.Predict(x)
		if err != nil {
			return nil, err
		}
		probs = append(probs, predict[0])
	}
	return probs, nil
}

func (ss *SmartStrategy) Predict(
	X [][]float64,
) ([]int, error) {
	predicts := make([]int, 0)
	for _, x := range X {
		predict, err := ss.model.Predict(x)
		if err != nil {
			return nil, err
		}
		if predict[0] > ss.threshold {
			predicts = append(predicts, 1)
		} else {
			predicts = append(predicts, 0)
		}
	}
	return predicts, nil
}

func (ss *SmartStrategy) Validate(xTest [][]float64, yTest []float64) error {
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

func (ss *SmartStrategy) SaveModel(outputPath string) error {
	err := ss.model.PersistToFile(outputPath)
	return err
}

// ML metrics
func ConfusionMatrix(yTrue []int, yPred []int) [][]int {
	numClasses := max(slices.Max(yTrue), slices.Max(yPred)) + 1
	confusionMatrix := make([][]int, numClasses)
	for i := 0; i < numClasses; i++ {
		confusionMatrix[i] = make([]int, numClasses)
	}
	for i := range yTrue {
		confusionMatrix[yPred[i]][yTrue[i]] += 1
	}
	return confusionMatrix
}

func Precision(yTrue []int, yPred []int, targetClass int) float64 {
	confusionMatrix := ConfusionMatrix(yTrue, yPred)
	truePredicts := float64(confusionMatrix[targetClass][targetClass])
	allPredicts := 0.0
	for i := range len(confusionMatrix) {
		allPredicts += float64(confusionMatrix[i][targetClass])
	}
	return truePredicts / allPredicts
}

func Recall(yTrue []int, yPred []int, targetClass int) float64 {
	confusionMatrix := ConfusionMatrix(yTrue, yPred)
	truePredicts := float64(confusionMatrix[targetClass][targetClass])
	allClassSamples := 0.0
	for i := range len(confusionMatrix) {
		allClassSamples += float64(confusionMatrix[targetClass][i])
	}
	return truePredicts / allClassSamples
}

func F1(yTrue []int, yPred []int, targetClass int) float64 {
	recall := Recall(yTrue, yPred, targetClass)
	precision := Precision(yTrue, yPred, targetClass)
	return 2 * recall * precision / (precision + recall)
}

func Accuracy(yTrue []int, yPred []int) float64 {
	confusionMatrix := ConfusionMatrix(yTrue, yPred)
	truePredicts := 0.0
	for i := range len(confusionMatrix) {
		truePredicts += float64(confusionMatrix[i][i])
	}
	return truePredicts / float64(len(yPred))
}

// ML functions
func ShuffleData[T, C any](X []T, Y []C) ([]T, []C) {
	xDest := make([]T, len(X))
	yDest := make([]C, len(X))
	perm := rand.Perm(len(X))
	for i, v := range perm {
		xDest[v] = X[i]
		yDest[v] = Y[i]
	}
	return xDest, yDest
}

func TrainTestSplit(
	X [][]float64, Y []float64,
	testSize float64,
) ([][]float64, []float64, [][]float64, []float64) {
	X, Y = ShuffleData(X, Y)

	testSetSize := int64(testSize * float64(len(X)))

	return X[testSetSize:], Y[testSetSize:], X[:testSetSize], Y[:testSetSize]
}

/*
func Validate(xTest [][]float64, yTest []float64) error {
	model := linear.NewLogistic(base.BatchGA, .000001, 0, 1000, xTrain, yTrain)
	_ = model.Learn()
	for i := range xTest {
		predict, _ := model.Predict(xTest[i])
		fmt.Println(predict)
	}
}
*/

//	@title	Web Crawler
//	@version

//	@securityDefinitions.apikey	ApiKeyAuth
//	@in							query
//	@name						api_key

func main() {
	corpus := []string{
		"this is the first document",
		"this document is the second document",
		"and this is the third one",
		"is this the first document",
	}
	tfidfVctorizer := tfidf.New(
		corpus,
		tokenizers.NewNGramTokenizer(true, 2, 5, 1),
	)
	fmt.Println(tfidfVctorizer.GetFeatures())
	tfidfVctorizer.SaveToJSON("aboba.json")
	tfidfVctorizer, _ = tfidf.NewFromJSON("aboba.json")
	fmt.Println(tfidfVctorizer.GetFeatures())
	/*
		X := [][]float64{}
		Y := []float64{}
		for i := -40; i < 40; i += 4 {
			for j := -40; j < 40; j += 4 {
				for k := -40; k < 40; k += 4 {
					X = append(
						X,
						[]float64{float64(i), float64(j), float64(k)},
					)
					if 10*i+j/20+k > 0 {
						Y = append(Y, 1.0)
					} else {
						Y = append(Y, 0.0)
					}
				}
			}
		}
		_, _, xTest, yTest := TrainTestSplit(X, Y, 0.2)
		ss, _ := NewFromFile("aboba.weights", 0.5)
		ss.Validate(xTest, yTest)
	*/
	/*
		model := linear.NewLogistic(base.BatchGA, .000001, 0, 1000, xTrain, yTrain)
		_ = model.Learn()
		for i := range xTest {
			predict, _ := model.Predict(xTest[i])
			fmt.Println(predict)
		}
		model.PersistToFile()
	*/
}
