// Package mapx provides generic helpers for writing to maps, including nested
// maps and maps of slices. The helpers initialize nil maps on demand.
//
// Callers must synchronize access to shared maps when any goroutine may write.
package mapx
