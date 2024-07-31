package logreg

import "slices"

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
