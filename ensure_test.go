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
