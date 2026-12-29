# mapx

Generic map helpers for Go 1.18+ with zero dependencies.

`mapx.Ensure` lets you write to a map without a separate nil check.
`mapx.Nested` does the same for nested maps. `mapx.Append` groups values by key
in a map of slices. All three helpers initialize nil maps on demand and reuse
non-nil maps, even when empty.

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

## Why Nested?

When counting HTTP responses by path and status code, you may need to
initialize both `hits` and `hits[path]` before the first write.

**Without mapx**

```go
if hits == nil {
	hits = make(map[string]map[int]int)
}
if hits[path] == nil {
	hits[path] = make(map[int]int)
}
hits[path][status]++
```

**With mapx**

```go
mapx.Nested(&hits, path)[status]++
```

`Nested` initializes the outer map if needed. If the key is missing or its
value is nil, it creates and stores a new inner map. Otherwise it returns
the existing inner map, even if it is empty.

## Why Append?

When grouping users by role, you can append to a nil slice, but you need
a non-nil map to store the result.

**Without mapx**

```go
if groups == nil {
	groups = make(map[string][]string)
}
groups[role] = append(groups[role], name)
```

**With mapx**

```go
mapx.Append(&groups, role, name)
```

`Append` initializes the map on the first write and stores the updated slice
under the same key.

## Installation

```sh
go get github.com/arbachak/mapx
```

## Usage

```go
import "github.com/arbachak/mapx"
```

### Ensure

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

### Nested

Repeated calls for the same path update the same set of counters.

```go
var hits map[string]map[int]int
mapx.Nested(&hits, "/orders")[200]++
mapx.Nested(&hits, "/orders")[200]++
mapx.Nested(&hits, "/orders")[404]++
// hits["/orders"][200] == 2
// hits["/orders"][404] == 1
```

### Append

`Append` adds one or more values to a group, preserving order and duplicates.

```go
var groups map[string][]string
mapx.Append(&groups, "editors", "Ana")
more := []string{"Bo", "Cam"}
mapx.Append(&groups, "editors", more...)
// groups["editors"] contains ["Ana", "Bo", "Cam"]
```

With no values, `Append` leaves the map untouched. Passing an empty slice
as `values...` won't initialize a nil map or create a missing key.

## Map semantics

- Pass the address of a map variable or field. Passing a nil pointer causes
  a panic unless you call `Append` with no values.
- Interface key types such as `any` require Go 1.20+. For a map keyed by
  `any`, pass a string variable `key` as `any(key)` to `Nested` or `Append`.
- For a map of `[]any` slices, pass a string variable `value` as
  `mapx.Append(&m, key, any(value))`.
- Synchronize access to shared maps when any goroutine may write.
