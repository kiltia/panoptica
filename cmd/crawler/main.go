package main

import (
	"crawler/internal/discoverer/embedders"
	"fmt"
)

func main() {
	brancher, err := embedders.NewBrancherFromDir("models")
	if err != nil {
		fmt.Println("ABOBA")
	}
	emb, _ := brancher.GetEmbedding(
		"this is the first document",
	)
	fmt.Println(emb)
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
