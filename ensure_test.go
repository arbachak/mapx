package mapx_test

import (
	"net/url"
	"testing"

	"github.com/arbachak/mapx"
)

func TestEnsure(t *testing.T) {
	var counts map[string]int
	mapx.Ensure(&counts)["orders"]++
	if counts["orders"] != 1 {
		t.Fatalf("counts after first write = %v, want orders=1", counts)
	}

	alias := counts
	mapx.Ensure(&counts)["orders"]++
	if alias["orders"] != 2 || counts["orders"] != 2 {
		t.Errorf("counts = %v, original map = %v, want orders=2 in both", counts, alias)
	}
}

func TestEnsureKeepsEmptyMap(t *testing.T) {
	values := url.Values{}
	alias := values
	mapx.Ensure(&values).Add("tag", "go")
	if alias.Get("tag") != "go" {
		t.Errorf("original map = %v, want tag=go", alias)
	}
}

func TestEnsureInterfaceValues(t *testing.T) {
	var values map[int]any
	mapx.Ensure(&values)[42] = "go"
	if got := values[42]; got != "go" {
		t.Errorf("values[42] = %v, want go", got)
	}
}

func TestEnsureNilPointer(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Ensure with a nil pointer did not panic")
		}
	}()
	var p *map[string]int
	mapx.Ensure(p)
}

func TestNested(t *testing.T) {
	type queries map[string]url.Values
	byPath := queries{}
	alias := byPath
	mapx.Nested(&byPath, "/items").Add("tag", "go")
	items := byPath["/items"]
	mapx.Nested(&byPath, "/items").Add("tag", "js")
	mapx.Nested(&byPath, "/orders").Set("page", "1")

	if got := items["tag"]; len(got) != 2 || got[0] != "go" || got[1] != "js" {
		t.Errorf("tags = %v, want [go js]", got)
	}
	if got := alias["/orders"].Get("page"); got != "1" {
		t.Errorf("orders page = %q, want 1", got)
	}
	if len(alias) != 2 || len(alias["/items"]) != 1 || len(alias["/orders"]) != 1 {
		t.Errorf("queries = %v, want two paths with one parameter each", alias)
	}
}

func TestNestedNilAndEmpty(t *testing.T) {
	empty := map[string]int{}
	m := map[int]map[string]int{1: nil, 2: empty}
	mapx.Nested(&m, 1)["x"]++
	mapx.Nested(&m, 2)["y"]++
	if got := m[1]; len(got) != 1 || got["x"] != 1 {
		t.Errorf("m[1] = %v, want map[x:1]", got)
	}
	if m[2]["y"] != 1 || empty["y"] != 1 {
		t.Errorf("m[2] = %v, original empty map = %v, want y=1 in both", m[2], empty)
	}
}

func TestNestedNilPointer(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Nested with a nil pointer did not panic")
		}
	}()
	var p *map[string]map[int]int
	mapx.Nested(p, "key")
}
