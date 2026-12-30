# mapx

Generic map helpers for Go 1.18+ with zero dependencies.

`mapx.Ensure` lets you write to a map without a separate nil check.
`mapx.Nested` does the same for nested maps. `mapx.Append` groups values by key
in a map of slices. These three helpers initialize nil maps on demand and reuse
non-nil maps, even when empty.

`mapx.GetOr` returns a fallback for a missing key without changing the map.
`mapx.GetOrInit` creates and stores a value only when the key is missing.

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

## Why GetOr?

Suppose an operation gets three retries by default. Setting its retry limit
to zero disables retries. A plain `retries[operation]` lookup returns zero
both for a missing key and for a stored zero.

**Without mapx**

```go
limit, ok := retries[operation]
if !ok {
	limit = 3
}
```

**With mapx**

```go
limit := mapx.GetOr(retries, operation, 3)
```

## Why GetOrInit?

Suppose each service writes to its own log buffer. The `logs` map can start
out nil. You only need to call `newLog` for the first message from each service.

**Without mapx**

```go
log, ok := logs[service]
if !ok {
	log = newLog()
	if logs == nil {
		logs = make(map[string]*strings.Builder)
	}
	logs[service] = log
}
log.WriteString(message)
```

**With mapx**

```go
mapx.GetOrInit(&logs, service, newLog).WriteString(message)
```

This example assumes that every stored buffer is non-nil. If a key holds a
nil pointer, `GetOrInit` returns it without calling `newLog`.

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

### GetOr

`GetOr` returns the stored value, including `0`, `false`, or `nil`. It uses
the fallback only when the key is missing. For this example, also import `fmt`.

```go
retries := map[string]int{"upload": 0}
fmt.Println(mapx.GetOr(retries, "upload", 3))   // 0
fmt.Println(mapx.GetOr(retries, "download", 3)) // 3
```

Go evaluates the fallback argument before the call, even when the key exists.

### GetOrInit

Pass a function to `GetOrInit` to create a value on demand. The first call
below stores a new buffer. The second call reuses it without calling `newLog`
again. For this example, also import `fmt` and `strings`.

```go
var logs map[string]*strings.Builder
newLog := func() *strings.Builder { return new(strings.Builder) }
mapx.GetOrInit(&logs, "api", newLog).WriteString("started")
mapx.GetOrInit(&logs, "api", newLog).WriteString(" ok")
fmt.Println(logs["api"].String()) // started ok
```

`GetOrInit` returns any stored value, including `0`, `false`, or `nil`.
For a missing key, it calls the function once and stores the result, even
if the result is nil. It initializes a nil map only after the function returns.

## Map semantics

- Pass the address of a map variable or field to `Ensure`, `Nested`, `Append`,
  and `GetOrInit`. A nil pointer causes a panic unless you call `Append` with
  no values.
- Pass the map itself to `GetOr`. If the map is nil, `GetOr` returns the fallback.
- Passing a nil function to `GetOrInit` causes a panic only if the key is missing.
- Interface key types such as `any` require Go 1.20+. For a map keyed by
  `any`, pass a string variable `key` as `any(key)` to `Nested`, `Append`, `GetOr`,
  or `GetOrInit`.
- For a map of `[]any` slices, pass a string variable `value` as
  `mapx.Append(&m, key, any(value))`.
- For a map of `any` values, pass an `int` variable `fallback` as
  `mapx.GetOr(m, key, any(fallback))`. For `GetOrInit`, use a function that
  returns `any`, such as `func() any { return 42 }`.
- Synchronize access to shared maps when any goroutine may write.
