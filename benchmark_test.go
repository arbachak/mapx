package mapx_test

import (
	"testing"

	"github.com/arbachak/mapx"
)

var benchMap map[string]int

func BenchmarkEnsureFirstWrite(b *testing.B) {
	b.Run("Mapx", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var m map[string]int
			mapx.Ensure(&m)["x"]++
			benchMap = m
		}
	})
	b.Run("Direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			m := make(map[string]int)
			m["x"]++
			benchMap = m
		}
	})
}

func BenchmarkEnsure(b *testing.B) {
	b.Run("Mapx", func(b *testing.B) {
		m := map[string]int{"x": 0}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			mapx.Ensure(&m)["x"]++
		}
		benchMap = m
	})
	b.Run("Direct", func(b *testing.B) {
		m := map[string]int{"x": 0}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if m == nil {
				m = make(map[string]int)
			}
			m["x"]++
		}
		benchMap = m
	})
}
