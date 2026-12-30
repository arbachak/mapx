package mapx

// Append appends values to the slice at key, initializing a nil map if needed.
// With no values, Append does nothing. Otherwise it panics if m itself is nil.
func Append[M ~map[K]S, K comparable, S ~[]E, E any](m *M, key K, values ...E) {
	if len(values) == 0 {
		return
	}
	dst := Ensure(m)
	dst[key] = append(dst[key], values...)
}

// GetOrInit returns the value at key, even if it's zero or nil.
// If the key is missing, it stores and returns newValue().
// It panics if m is nil or if newValue is nil for a missing key.
func GetOrInit[M ~map[K]V, K comparable, V any](m *M, key K, newValue func() V) V {
	if value, ok := (*m)[key]; ok {
		return value
	}
	value := newValue()
	Ensure(m)[key] = value
	return value
}
