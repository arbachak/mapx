// Package mapx provides a generic helper for initializing nil maps on demand.
//
// Callers must synchronize access to shared maps when any goroutine may write.
package mapx
