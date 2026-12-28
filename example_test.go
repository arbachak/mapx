package mapx_test

import (
	"fmt"
	"net/http"

	"github.com/arbachak/mapx"
)

func ExampleEnsure() {
	var headers http.Header
	mapx.Ensure(&headers).Set("Accept", "application/json")
	fmt.Println(headers.Get("Accept"))
	// Output: application/json
}

func ExampleNested() {
	var hits map[string]map[int]int
	mapx.Nested(&hits, "/orders")[200]++
	mapx.Nested(&hits, "/orders")[200]++
	fmt.Println(hits["/orders"][200])
	// Output: 2
}
