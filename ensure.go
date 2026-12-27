package mapx

// Ensure returns *m, initializing it if it is nil.
// It panics if m itself is nil.
func Ensure[M ~map[K]V, K comparable, V any](m *M) M {
	if *m == nil {
		*m = make(M)
	}
	return *m
}
