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
