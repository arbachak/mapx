package mapx_test

import (
	"reflect"
	"testing"

	"github.com/arbachak/mapx"
)

func TestGetOr(t *testing.T) {
	type limits map[string]int
	m := limits{"disabled": 0, "custom": 7}
	for key, want := range map[string]int{"disabled": 0, "custom": 7, "missing": 3} {
		if got := mapx.GetOr(m, key, 3); got != want {
			t.Errorf("GetOr(m, %q, 3) = %d, want %d", key, got, want)
		}
	}
	if !reflect.DeepEqual(m, limits{"disabled": 0, "custom": 7}) {
		t.Errorf("GetOr changed the map: %v", m)
	}
	if got := mapx.GetOr(nil, "missing", 3); got != 3 {
		t.Errorf("GetOr on a nil map = %d, want 3", got)
	}
}

func TestGetOrNilValue(t *testing.T) {
	m := map[int][]string{1: nil}
	fallback := []string{"go"}
	if got := mapx.GetOr(m, 1, fallback); got != nil {
		t.Errorf("GetOr returned %v for a stored nil slice", got)
	}
	if got := mapx.GetOr(m, 2, fallback); len(got) != 1 || got[0] != "go" {
		t.Errorf("GetOr for a missing key = %v, want %v", got, fallback)
	}
}
