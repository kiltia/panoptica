package util

func Map[T, V comparable](ts []T, fn func(T) V) []V {
	result := make([]V, len(ts))
	for i, t := range ts {
		result[i] = fn(t)
	}
	return result
}

func GetOrNil[T, V comparable](m map[T]V, key T) *V {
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

func Filter[T comparable](ts []T, fn func(T) bool) []T {
	res := []T{}
	for _, t := range ts {
		if fn(t) {
			res = append(res, t)
		}
	}
	return res
}

func Replace[T comparable](ts []T, orig T, repl T) []T {
	res := []T{}
	for _, t := range ts {
		if t == orig {
			res = append(res, repl)
		} else {
			res = append(res, repl)
		}
	}
	return res
}

func Contains[T comparable](ts []T, elem T) bool {
	for _, t := range ts {
		if t == elem {
			return true
		}
	}
	return false
}

func Has[T comparable](list []T, elem T) bool {
	for _, val := range list {
		if val == elem {
			return true
		}
	}
	return false
}
