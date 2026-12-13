// Package main example on how to use gofieldselect.GetValue to transform a DAO object to a DTO with field selection.
package main

import (
	"fmt"

	"examples"

	"github.com/golaxo/gofieldselect"
)

func main() {
	user := examples.User{
		Name:    "John",
		Surname: "Doe",
		Age:     18,
		Address: &examples.Address{
			Street: "Example",
			Number: 1,
		},
	}

	selectedFields, err := gofieldselect.Parse("name,address(street)")
	if err != nil {
		panic(err)
	}

	var address *examples.Address
	addressSelectedFields, ok := selectedFields.Contains("address")
	if ok {
		address = &examples.Address{
			Street: gofieldselect.Get(addressSelectedFields.Child, "street", user.Address.Street),
			Number: gofieldselect.Get(addressSelectedFields.Child, "number", user.Address.Number),
		}
	}

	dto := examples.User{
		Name:    gofieldselect.Get(selectedFields, "name", user.Name),
		Surname: gofieldselect.Get(selectedFields, "surname", user.Surname),
		Age:     gofieldselect.Get(selectedFields, "age", user.Age),
		Address: address,
	}

	fmt.Printf("Source: \n %+v\n", examples.ToIndentedJson(user))
	fmt.Printf("Selected: \n%+v\n", examples.ToIndentedJson(dto))
}
