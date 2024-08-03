package main

import (
	"crawler/internal/discoverer"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

func getPathText(finalUrl string) string {
	parsedURL, _ := url.Parse(finalUrl)
	urlString := fmt.Sprintf(
		"%s %s %s",
		parsedURL.Path,
		parsedURL.RawQuery,
		parsedURL.Fragment,
	)

	nonWordCharRegex := regexp.MustCompile(`[\W_]+`)
	urlString = nonWordCharRegex.ReplaceAllString(urlString, " ")

	spaceRegex := regexp.MustCompile(`\s+`)
	urlString = spaceRegex.ReplaceAllString(urlString, " ")

	urlString = strings.TrimSpace(urlString)

	return urlString
}

func main() {
	disc, _ := discoverer.NewFromFile("model")
	emb1, _ := disc.TextFeatureExtractor.GetEmbedding(
		"Question",
	)
	emb2, _ := disc.PathFeatureExtractor.GetEmbedding(
		getPathText(
			"https://stackoverflow.com/questions/1821811/how-to-read-write-from-to-a-file-using-go",
		),
	)
	emb1 = append(emb1, emb2...)
	proba, _ := disc.LogisticRegression.PredictProbs([][]float64{emb1})
	fmt.Println(proba)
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
