// Package higher_order provides higher order functions such as any, all, filter, map and reduce
package higher_order

// AnySlice returns true if the predicate returns true for any member of the slice
func AnySlice[T any](s []T, predicate func(T) bool) bool {
	for _, v := range s {
		if predicate(v) {
			return true
		}
	}
	return false
}

// AllSlice returns true if the predicate returns true for all members of the slice
func AllSlice[T any](s []T, predicate func(T) bool) bool {
	for _, v := range s {
		if !predicate(v) {
			return false
		}
	}
	return true
}

// FilterSlice returns only those members of the slice for which the predicate returns true
func FilterSlice[T any](s []T, predicate func(T) bool) []T {
	n := make([]T, 0)
	for _, v := range s {
		if predicate(v) {
			n = append(n, v)
		}
	}
	return n
}

// MapSlice returns a new slice of the same length as s, but with each member of the slice transformed by fn
func MapSlice[T any](s []T, fn func(T) T) []T {
	n := make([]T, 0)
	for _, v := range s {
		n = append(n, fn(v))
	}
	return n
}

// ReduceSlice returns a single value of type T that has been accumulated from the values of s by fn
func ReduceSlice[T any](s []T, fn func(T, T) T) T {
	var a T
	for _, v := range s {
		a = fn(a, v)
	}
	return a
}
