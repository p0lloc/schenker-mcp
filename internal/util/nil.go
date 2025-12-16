package util

// MapOrDefault returns the result of applying the map function to the nillable value or the default value if the value is nil
func MapOrDefault[T any, R any](nillable *T, mapFunction func(T) R, defaultValue R) R {
	if nillable == nil {
		return defaultValue
	}

	return mapFunction(*nillable)
}
