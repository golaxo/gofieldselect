# Go Field Select

[![version](https://img.shields.io/github/v/release/golaxo/gofieldselect)](https://img.shields.io/github/v/release/golaxo/gofieldselect)
[![CI](https://github.com/golaxo/gofieldselect/actions/workflows/ci.yml/badge.svg)](https://github.com/golaxo/gofieldselect/actions/workflows/ci.yml)
[![PR checks](https://github.com/golaxo/gofieldselect/actions/workflows/pr-checks.yml/badge.svg)](https://github.com/golaxo/gofieldselect/actions/workflows/pr-checks.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/golaxo/gofieldselect)](https://goreportcard.com/report/github.com/golaxo/gofieldselect)

> [!WARNING]
> GoFieldSelect API may change before the first major release.

A powerful `select` query parameter implementation based on [Field selection][field-selection] for filtering desired fields in a REST API.

## ⬇️ Getting Started

To start using it:

```bash
go get github.com/golaxo/gofieldselect@latest
```

### Generate selectors (no runtime reflection)

Add a `go:generate` directive immediately before the struct declaration:

```go
//go:generate go run github.com/golaxo/gofieldselect/cmd/gofieldselect

type User struct {
    Name    string   `json:"name,omitempty"`
    Age     int      `json:"age,omitempty"`
    Address *Address `json:"address,omitempty"`
}

type Address struct {
    Street string `json:"street,omitempty"`
    Number int    `json:"number,omitempty"`
}
```

Run `go generate ./...` to create the selector code, and regenerate it after changing the structs.
The generator infers the type from the declaration following the directive; blank lines and comments
may separate them. For grouped type declarations, or when running the command directly, specify
the type explicitly with `-type User`.
Commit the generated file so consumers can build the package without running the generator.
Then call the generated method:

```go
fields, err := gofieldselect.Parse("name,address(street)")
if err != nil {
    return err
}

selected := user.SelectFields(fields) // User
```

`SelectFields` has a value receiver and returns a new value with unselected fields zeroed. It can
also be called on a non-nil pointer, but still returns a value; calling it on a nil pointer panics.
A parsed selection can be reused across multiple values. Selected fields can
still share underlying data with the source, particularly when selected without child fields;
the generated selectors do not promise a deep copy.

Zeroed fields are not necessarily omitted from JSON. Use appropriate JSON tags such as
`omitempty`, noting that these also omit selected fields whose values are zero.
See [examples/generate](./examples/generate/main.go) for a complete example.

The generator supports nested structs, pointers, slices, arrays and maps, including recursive types.
The requested root must be a non-generic named struct; cgo packages are not supported.
Generation uses the active Go build configuration, but the output does not inherit build tags.
Generate only for types available in all applicable configurations, or use `-output` with an
appropriate OS/architecture-specific filename. Arbitrary custom build tags are not propagated.
The output file must be in the current package directory.

### Using Get for each field

```go
fields, err := gofieldselect.Parse("name,address(street)")
if err != nil {
    return err
}

var address *examples.Address
if selected, ok := fields.Contains("address"); ok && user.Address != nil {
    address = &examples.Address{
        Street: gofieldselect.Get(selected.Child, "street", user.Address.Street),
        Number: gofieldselect.Get(selected.Child, "number", user.Address.Number),
    }
}

dto := examples.User{
    Name:    gofieldselect.Get(fields, "name", user.Name),
    Surname: gofieldselect.Get(fields, "surname", user.Surname),
    Age:     gofieldselect.Get(fields, "age", user.Age),
    Address: address,
}

// dto only contains `name` and `address.street` set, the rest of the fields contain the default value.
```

Check [examples/get](./examples/get/main.go) to see it in action.

### Reflection for an existing instance

```go
n, _ := gofieldselect.Parse("name,surname")
src := User{Name: "John", Surname: "Doe", Age: 20}
selected, _ := gofieldselect.GetWithReflection(n, src)
// selected only contains `name` and `surname` set, `age` is set to its default value.
```

### Select fields in one call

```go
src := User{Name: "John", Surname: "Doe", Age: 20}
selected, err := gofieldselect.Select("name,surname", src)
if err != nil {
    return err
}
// selected only contains `name` and `surname` set, `age` is set to its default value.
```

`Select` parses the selection and applies it with reflection. For more control, use `Parse` and `GetWithReflection` separately.

Check [examples/getwithreflection](./examples/getwithreflection/main.go) to see it in action.

Nested selections are also applied to struct elements in slices and arrays, and to struct values in maps.
For example, `addresses(street)` keeps only `street` for every address in the collection.
Parse errors include the byte offset and unexpected token, and can be matched against the exported sentinel errors with `errors.Is`.

## 🚀 Features

GoFieldSelect provides a way to return only certain fields. It can be used as a query parameter in your REST endpoints.

Imagine you have the following JSON:

```json
{
  "id": 1,
  "name": "John",
  "address": {
    "street": "Example street",
    "number": "1"
  }
}
```

### Root field selection

JSON selecting some fields: `?fields=id,name`:

```json
{
  "id": 1,
  "name": "John"
}
```

### Nested field selection

JSON selecting some fields: `?fields=id,name,address(street)`:

```json
{
  "id": 1,
  "name": "John",
  "address": {
    "street": "Example street"
  }
}
```

[field-selection]: https://learn.microsoft.com/en-us/azure/data-api-builder/keywords/select-rest
