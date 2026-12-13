package main

import (
	"fmt"

	"examples"

	"github.com/golaxo/gofieldselect"
)

func main() {
	selectedFields := "name,surname"
	src := examples.DefaultUserExample()

	selected, err := gofieldselect.Select(selectedFields, src)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Source: \n %+v\n", examples.ToIndentedJson(src))
	fmt.Printf("Selected: \n%+v\n", examples.ToIndentedJson(selected))
}
