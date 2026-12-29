package mapx

// GetOr returns the value at key in m, or fallback if key is absent.
// It leaves m unchanged.
func GetOr[K comparable, V any](m map[K]V, key K, fallback V) V {
	if value, ok := m[key]; ok {
		return value
	}
	return fallback
}
