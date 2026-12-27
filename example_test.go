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
