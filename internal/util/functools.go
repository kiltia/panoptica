package util

// NOTE(sokunkov): This is now dead code. Delete if not needed.
func Map[T, V comparable](ts []T, fn func(T) V) []V {
	result := make([]V, len(ts))
	for i, t := range ts {
		result[i] = fn(t)
	}
	return result
}

func GetOrEmpty[T, V comparable](m map[T]V, key T) *V {
	val, ok := m[key]
	if ok {
		return &val
	}
	return nil
}

func Keys[T, V comparable](m map[T]V) []T {
	keys := make([]T, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
