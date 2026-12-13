// Command gofieldselect generates statically typed field selectors.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/golaxo/gofieldselect/internal/generator"
)

func main() {
	typeName := flag.String("type", "", "struct type name (inferred from the go:generate directive if omitted)")
	output := flag.String("output", "", "output file (default: lowercase type name + _fieldselect_gen.go)")

	flag.Parse()

	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: gofieldselect [-type Type] [-output file]")
		os.Exit(2) //nolint:mnd // Standard exit status for command-line usage errors.
	}

	if *typeName == "" {
		inferred, err := inferType(os.Getenv("GOFILE"), os.Getenv("GOLINE"))
		if err != nil {
			fmt.Fprintln(os.Stderr, "gofieldselect:", err)
			os.Exit(1)
		}

		*typeName = inferred
	}

	if err := generator.Generate(*typeName, *output); err != nil {
		fmt.Fprintln(os.Stderr, "gofieldselect:", err)
		os.Exit(1)
	}
}
