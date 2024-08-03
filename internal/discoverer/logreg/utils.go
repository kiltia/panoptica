package logreg

import "math/rand"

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

func TrainTestSplit[T any](
	X []T, Y []T,
	testSize float64,
) ([]T, []T, []T, []T) {
	X, Y = ShuffleData(X, Y)

	testSetSize := int64(testSize * float64(len(X)))

	return X[testSetSize:], Y[testSetSize:], X[:testSetSize], Y[:testSetSize]
}
