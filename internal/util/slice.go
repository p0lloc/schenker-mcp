package util

// SliceFind returns the first element in the slice for which the predicate returns true or nil if no element matches
func SliceFind[T any](s []T, p func(T) bool) *T {
	for _, v := range s {
		if p(v) {
			return &v
		}
	}
	return nil
}

// SliceIndexOrNil returns the element at the given index or nil if the index is out of bounds
func SliceIndexOrNil[T any](s []T, index int) *T {
	if index < len(s) {
		return &s[index]
	}

	return nil
}

// SliceMap returns a new slice with the results of applying the function to each element
func SliceMap[T, U any](s []T, f func(T) U) []U {
	r := make([]U, len(s))
	for i, v := range s {
		r[i] = f(v)
	}
	return r
}
