package mapx_test

import (
	"reflect"
	"testing"

	"github.com/arbachak/mapx"
)

func TestAppend(t *testing.T) {
	type tags []string
	type groups map[int]tags
	m := groups{}
	alias := m
	mapx.Append(&m, 1, "go")
	mapx.Append(&m, 1, "js", "go")
	m[2] = nil
	batch := tags{"rust", "c"}
	mapx.Append(&m, 2, batch...)
	batch[0] = "changed"

	want := groups{1: {"go", "js", "go"}, 2: {"rust", "c"}}
	if !reflect.DeepEqual(m, want) || !reflect.DeepEqual(alias, want) {
		t.Errorf("map = %v, original = %v, want %v", m, alias, want)
	}
}

func TestAppendNoValues(t *testing.T) {
	var m map[string][]int
	mapx.Append(&m, "a")
	if m != nil {
		t.Error("Append initialized a nil map without values")
	}

	m = map[string][]int{"a": {1}}
	mapx.Append(&m, "b", []int{}...)
	mapx.Append(&m, "a")
	if len(m) != 1 || len(m["a"]) != 1 || m["a"][0] != 1 {
		t.Errorf("Append without values changed the map: %v", m)
	}

	var p *map[string][]int
	mapx.Append(p, "a")
}

func TestAppendNilPointer(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Append with a nil pointer and a value did not panic")
		}
	}()
	var p *map[string][]int
	mapx.Append(p, "a", 1)
}
