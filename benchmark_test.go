package mapx_test

import (
	"testing"

	"github.com/arbachak/mapx"
)

var (
	benchMap       map[string]int
	benchNestedMap map[string]map[int]int
	benchSliceMap  map[string][]int
	benchValue     int
)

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

func BenchmarkNestedFirstWrite(b *testing.B) {
	b.Run("Mapx", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var m map[string]map[int]int
			mapx.Nested(&m, "x")[200]++
			benchNestedMap = m
		}
	})
	b.Run("Direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			m := make(map[string]map[int]int)
			m["x"] = make(map[int]int)
			m["x"][200]++
			benchNestedMap = m
		}
	})
}

func BenchmarkNested(b *testing.B) {
	b.Run("Mapx", func(b *testing.B) {
		m := map[string]map[int]int{"x": {200: 0}}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			mapx.Nested(&m, "x")[200]++
		}
		benchNestedMap = m
	})
	b.Run("Direct", func(b *testing.B) {
		m := map[string]map[int]int{"x": {200: 0}}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if m == nil {
				m = make(map[string]map[int]int)
			}
			inner := m["x"]
			if inner == nil {
				inner = make(map[int]int)
				m["x"] = inner
			}
			inner[200]++
		}
		benchNestedMap = m
	})
}

func BenchmarkAppendFirstWrite(b *testing.B) {
	b.Run("Mapx", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var m map[string][]int
			mapx.Append(&m, "x", i)
			benchSliceMap = m
		}
	})
	b.Run("Direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			m := make(map[string][]int)
			m["x"] = append(m["x"], i)
			benchSliceMap = m
		}
	})
}

func BenchmarkAppend(b *testing.B) {
	b.Run("Mapx", func(b *testing.B) {
		m := map[string][]int{"x": make([]int, 0, 1)}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			mapx.Append(&m, "x", i)
			m["x"] = m["x"][:0]
		}
		benchSliceMap = m
	})
	b.Run("Direct", func(b *testing.B) {
		m := map[string][]int{"x": make([]int, 0, 1)}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if m == nil {
				m = make(map[string][]int)
			}
			m["x"] = append(m["x"], i)
			m["x"] = m["x"][:0]
		}
		benchSliceMap = m
	})
}

func BenchmarkGetOr(b *testing.B) {
	m := map[string]int{"Present": 0}
	for _, key := range []string{"Present", "Missing"} {
		b.Run(key+"/Mapx", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				benchValue = mapx.GetOr(m, key, 3)
			}
		})
		b.Run(key+"/Direct", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				value, ok := m[key]
				if !ok {
					value = 3
				}
				benchValue = value
			}
		})
	}
}

func BenchmarkGetOrInitFirstWrite(b *testing.B) {
	newValue := func() int { return 42 }
	b.Run("Mapx", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			var m map[string]int
			benchValue = mapx.GetOrInit(&m, "x", newValue)
			benchMap = m
		}
	})
	b.Run("Direct", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			value := newValue()
			m := make(map[string]int)
			m["x"] = value
			benchValue = value
			benchMap = m
		}
	})
}

func BenchmarkGetOrInit(b *testing.B) {
	newValue := func() int { return 42 }
	b.Run("Present/Mapx", func(b *testing.B) {
		m := map[string]int{"x": 0}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchValue = mapx.GetOrInit(&m, "x", newValue)
		}
	})
	b.Run("Present/Direct", func(b *testing.B) {
		m := map[string]int{"x": 0}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v, ok := m["x"]
			if !ok {
				v = newValue()
				if m == nil {
					m = make(map[string]int)
				}
				m["x"] = v
			}
			benchValue = v
		}
	})
	b.Run("Missing/Mapx", func(b *testing.B) {
		m := map[string]int{"other": 1}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			benchValue = mapx.GetOrInit(&m, "x", newValue)
			delete(m, "x")
		}
	})
	b.Run("Missing/Direct", func(b *testing.B) {
		m := map[string]int{"other": 1}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			v, ok := m["x"]
			if !ok {
				v = newValue()
				if m == nil {
					m = make(map[string]int)
				}
				m["x"] = v
			}
			benchValue = v
			delete(m, "x")
		}
	})
}
