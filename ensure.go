package mapx

// Ensure returns *m, initializing it if it is nil.
// It panics if m itself is nil.
func Ensure[M ~map[K]V, K comparable, V any](m *M) M {
	if *m == nil {
		*m = make(M)
	}
	return *m
}

// Nested returns the inner map at key, creating the outer map if needed
// and storing a new inner map if the key is missing or its value is nil.
// It panics if m itself is nil.
func Nested[Outer ~map[K1]Inner, Inner ~map[K2]V, K1, K2 comparable, V any](m *Outer, key K1) Inner {
	outer := Ensure(m)
	inner := outer[key]
	if inner == nil {
		inner = make(Inner)
		outer[key] = inner
	}
	return inner
}
