package tfidf

import "math"

func l2Normalize(arr []float64) []float64 {
	x2 := 0.0
	for i := range arr {
		x2 += (arr[i] * arr[i])
	}
	x2 = math.Sqrt(x2)
	normalizedArr := make([]float64, len(arr))
	for i := range arr {
		normalizedArr[i] = arr[i] / x2
		if math.IsNaN(normalizedArr[i]) {
			normalizedArr[i] = 0
		}
	}
	return normalizedArr
}
