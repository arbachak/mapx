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

func TestGetOrInit(t *testing.T) {
	type nodes map[string]*int
	var m nodes
	calls := 0
	newNode := func() *int {
		calls++
		return new(int)
	}

	first := mapx.GetOrInit(&m, "a", newNode)
	if first == nil || m["a"] != first || calls != 1 {
		t.Fatalf("first = %p, stored = %p, calls = %d", first, m["a"], calls)
	}

	alias := m
	if got := mapx.GetOrInit(&m, "a", newNode); got != first || calls != 1 {
		t.Errorf("repeated lookup = %p, want %p and one call, got %d calls", got, first, calls)
	}

	other := mapx.GetOrInit(&m, "b", newNode)
	if other == nil || other == first || calls != 2 {
		t.Fatalf("second key = %p, first = %p, calls = %d", other, first, calls)
	}
	if len(m) != 2 || m["a"] != first || m["b"] != other || alias["b"] != other {
		t.Errorf("map = %v, original = %v, want both nodes in the original map", m, alias)
	}
}

func TestGetOrInitStoredZero(t *testing.T) {
	m := map[string]int{"disabled": 0}
	if got := mapx.GetOrInit(&m, "disabled", func() int { return 3 }); got != 0 {
		t.Errorf("GetOrInit returned %d for a stored zero, want 0", got)
	}
}

func TestGetOrInitNilValue(t *testing.T) {
	var m map[int][]byte
	got := mapx.GetOrInit(&m, 1, func() []byte { return nil })
	if value, ok := m[1]; !ok || value != nil || got != nil {
		t.Fatalf("GetOrInit returned %v, stored (%v, %t), want a present nil slice", got, value, ok)
	}
	if got := mapx.GetOrInit(&m, 1, nil); got != nil {
		t.Errorf("GetOrInit replaced a stored nil slice with %v", got)
	}
}

func TestGetOrInitFactoryPanic(t *testing.T) {
	var m map[int]string
	defer func() {
		if got := recover(); got != "failed" || m != nil {
			t.Errorf("panic = %v, map = %#v, want original panic and nil map", got, m)
		}
	}()
	mapx.GetOrInit(&m, 1, func() string { panic("failed") })
}

func TestGetOrInitNilFactory(t *testing.T) {
	var m map[int]int
	defer func() {
		if recover() == nil {
			t.Error("GetOrInit with a missing key and a nil factory did not panic")
		}
		if m != nil {
			t.Errorf("GetOrInit initialized the map before calling the factory: %v", m)
		}
	}()
	mapx.GetOrInit(&m, 1, nil)
}

func TestGetOrInitNilPointer(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("GetOrInit with a nil pointer did not panic")
		}
	}()
	var p *map[int]int
	mapx.GetOrInit(p, 1, func() int {
		t.Error("GetOrInit called the factory with a nil map pointer")
		return 1
	})
}
