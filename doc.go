// Package mapx provides generic helpers for reading and writing maps.
// Ensure, Nested, and Append initialize nil maps on demand. GetOr returns
// a fallback for missing keys without modifying the map.
//
// Callers must synchronize access to shared maps when any goroutine may write.
package mapx
