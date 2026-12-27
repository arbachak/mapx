# mapx

Generic map helper for Go 1.18+ with zero dependencies.

`mapx.Ensure` lets you write to a map without a separate nil check.
It initializes the map only when needed and preserves existing entries.

## Why Ensure?

Suppose an event has an optional `Labels` field. It may be nil or already
contain labels.

**Without mapx**

```go
if event.Labels == nil {
	event.Labels = make(map[string]string)
}
event.Labels["region"] = region
```

**With mapx**

```go
mapx.Ensure(&event.Labels)["region"] = region
```

Writing directly to a nil map would panic with `assignment to entry in nil map`.
With `Ensure`, the field can stay nil until the first write.

## Installation

```sh
go get github.com/arbachak/mapx
```

## Usage

```go
import "github.com/arbachak/mapx"
```

You can update a counter without a separate nil check.

```go
var counts map[string]int
mapx.Ensure(&counts)["orders"]++
mapx.Ensure(&counts)["orders"]++
// counts["orders"] == 2
```

`Ensure` preserves named map types and their methods. With `net/http` imported,
you can call `Set` directly on the returned `http.Header`.

```go
var headers http.Header
mapx.Ensure(&headers).Set("Accept", "application/json")
```

- Pass the address of a map variable or field. `Ensure` panics if the pointer itself is nil.
- Using `Ensure` with an interface key type such as `any` requires Go 1.20+.
- Synchronize access to shared maps when any goroutine may write.
