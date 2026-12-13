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

	fieldSelection, err := gofieldselect.Parse("name,address(street)")
	if err != nil {
		panic(err)
	}

	var address *examples.Address
	addressFieldSelectionNode, ok := fieldSelection.SelectField("address")
	if ok {
		address = &examples.Address{
			Street: gofieldselect.Get(addressFieldSelectionNode.Child, "street", user.Address.Street),
			Number: gofieldselect.Get(addressFieldSelectionNode.Child, "number", user.Address.Number),
		}
	}

	dto := examples.User{
		Name:    gofieldselect.Get(fieldSelection, "name", user.Name),
		Surname: gofieldselect.Get(fieldSelection, "surname", user.Surname),
		Age:     gofieldselect.Get(fieldSelection, "age", user.Age),
		Address: address,
	}

	fmt.Printf("Source: \n %+v\n", examples.ToIndentedJson(user))
	fmt.Printf("Selected: \n%+v\n", examples.ToIndentedJson(dto))
}
