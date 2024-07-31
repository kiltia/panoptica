package main

import (
	"fmt"

	"crawler/internal/discoverer/tfidf"
	"crawler/internal/discoverer/tokenizers"
)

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
