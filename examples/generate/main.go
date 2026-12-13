// Package main demonstrates generated field selection without runtime reflection.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/golaxo/gofieldselect"
)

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

func main() {
	user := User{
		Name:    "John",
		Age:     18,
		Address: &Address{Street: "Example Street", Number: 42},
	}

	fields, err := gofieldselect.Parse("name,address(street)")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	selected := user.SelectFields(fields)
	if err := json.NewEncoder(os.Stdout).Encode(selected); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
