package v1routes

func removePair(pairs []urlVariant, scheme string, prefix string) []urlVariant {
	newPairs := []urlVariant{}
	for _, pair := range pairs {
		if pair.Scheme != scheme || pair.Prefix != prefix {
			newPairs = append(newPairs, pair)
		}
	}
	return newPairs
}
