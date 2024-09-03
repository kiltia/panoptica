package tfidf

import "math"

func calculateTF(tokensArray []string) map[string]float64 {
	tf := make(map[string]float64)
	for _, token := range tokensArray {
		tf[token]++
	}
	return tf
}

func calculateIDF(tokensArray [][]string) ([]string, []float64) {
	idf := make(map[string]float64)
	totalDocs := len(tokensArray)
	for _, tokens := range tokensArray {
		seen := make(map[string]bool)
		for _, token := range tokens {
			if !seen[token] {
				seen[token] = true
				idf[token]++
			}
		}
	}
	idfArray := make([]float64, 0)
	features := make([]string, 0)
	for key, val := range idf {
		features = append(features, key)
		idfArray = append(idfArray, math.Log(float64(totalDocs+1)/(1.0+val))+1)
	}
	return features, idfArray
}
