# Go Field Select

[![version](https://img.shields.io/github/v/release/golaxo/gofieldselect)](https://img.shields.io/github/v/release/golaxo/gofieldselect)
[![CI](https://github.com/golaxo/gofieldselect/actions/workflows/ci.yml/badge.svg)](https://github.com/golaxo/gofieldselect/actions/workflows/ci.yml)
[![PR checks](https://github.com/golaxo/gofieldselect/actions/workflows/pr-checks.yml/badge.svg)](https://github.com/golaxo/gofieldselect/actions/workflows/pr-checks.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/golaxo/gofieldselect)](https://goreportcard.com/report/github.com/golaxo/gofieldselect)

> [!WARNING]
> GoFieldSelect is under heavy development.

A powerful `select` query parameter implementation based on [Field selection][field-selection] for filtering desired fields in a REST API.

## ⬇️ Getting Started

To start using it:

```bash
go get github.com/golaxo/gofieldselect@latest
```

And then use it either by

### Using Get for each field

```go
n, err := gofieldselect.Parse("name,address(street)")
an, _ := fieldSelection.SelectField("address")

dto := examples.User{
    Name:    gofieldselect.Get(n, "name", user.Name),
    Surname: gofieldselect.Get(n, "surname", user.Surname),
    Age:     gofieldselect.Get(n, "age", user.Age),
    Address: &examples.Address{
        Street: gofieldselect.Get(an.Child, "street", user.Address.Street),
        Number: gofieldselect.Get(an.Child, "number", user.Address.Number),
    },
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
