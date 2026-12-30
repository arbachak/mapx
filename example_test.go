package mapx_test

import (
	"fmt"
	"net/http"
	"strings"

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

func ExampleAppend() {
	var groups map[string][]string
	mapx.Append(&groups, "editors", "Ana")
	mapx.Append(&groups, "editors", "Bo", "Cam")
	fmt.Println(groups["editors"])
	// Output: [Ana Bo Cam]
}

func ExampleGetOr() {
	retries := map[string]int{"upload": 0}
	fmt.Println(mapx.GetOr(retries, "upload", 3))
	fmt.Println(mapx.GetOr(retries, "download", 3))
	// Output:
	// 0
	// 3
}

func ExampleGetOrInit() {
	var logs map[string]*strings.Builder
	newLog := func() *strings.Builder { return new(strings.Builder) }
	mapx.GetOrInit(&logs, "api", newLog).WriteString("started")
	mapx.GetOrInit(&logs, "api", newLog).WriteString(" ok")
	fmt.Println(logs["api"].String())
	// Output: started ok
}
