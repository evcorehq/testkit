# station

```go
import "example.com/charge/station"
```

Package station models a station.

Build a [Station] with [New]. A paragraph that is longer than one line of the
README must wrap, and a dash - inside it starts no list. It names
testmain_test.go, a\_ and [errors.New].

- first item
- second item

For example:

```text
station.New(station.Config{})
```

The package reference also explains:

- [Errors](https://pkg.go.dev/example.com/charge/station#hdr-Errors)

## Example

Name a station and read the name.

```go
s := station.New(station.Config{Name: "CS001"})
if s.Name() != "" {
    // Print it.
    fmt.Println(s.Name())
}
```

Output:

```text
CS001
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Name` | `string` | Name is the name of the station. |
| `Tags` | `map[string]string` | Tags are any of: one; two |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/example.com/charge/station#Config) | Config holds what a Station needs. |
| [`Station`](https://pkg.go.dev/example.com/charge/station#Station) | Station is one station. |
| [`New`](https://pkg.go.dev/example.com/charge/station#New) | New returns a Station. |
| [`StationClient`](https://pkg.go.dev/example.com/charge/station#StationClient) | StationClient calls the service. |
| [`NewStationClient`](https://pkg.go.dev/example.com/charge/station#NewStationClient) | NewStationClient returns a client. |
| [`MaxConnectors`](https://pkg.go.dev/example.com/charge/station#MaxConnectors) | MaxConnectors is the most connectors. |
| [`MinConnectors`](https://pkg.go.dev/example.com/charge/station#MinConnectors) | MinConnectors is the fewest connectors. |
| [`ErrNoName`](https://pkg.go.dev/example.com/charge/station#ErrNoName) | ErrNoName reports a missing name \| an empty one. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/example.com/charge/station).
This package is part of [`charge`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[New]: https://pkg.go.dev/example.com/charge/station#New
[Station]: https://pkg.go.dev/example.com/charge/station#Station
[errors.New]: https://pkg.go.dev/errors#New
