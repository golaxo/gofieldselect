package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"strconv"
	"strings"
)

// inferType uses the location provided by go generate, never a package-wide guess.
func inferType(filename, lineText string) (string, error) {
	const hint = "place the directive before a struct declaration or specify -type"

	line, err := strconv.Atoi(lineText)
	if filename == "" || err != nil || line < 1 {
		return "", fmt.Errorf("cannot infer type without GOFILE and GOLINE from go generate; %s", hint)
	}

	// GOFILE is supplied by the local go generate process and identifies the source to inspect.
	source, err := os.ReadFile(filename) //nolint:gosec // This command reads the caller's source file.
	if err != nil {
		return "", fmt.Errorf("read directive file: %w", err)
	}

	lines := strings.Split(string(source), "\n")
	if line > len(lines) || !strings.HasPrefix(lines[line-1], "//go:generate ") &&
		!strings.HasPrefix(lines[line-1], "//go:generate\t") {
		return "", fmt.Errorf("no go:generate directive at %s:%d; %s", filename, line, hint)
	}

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, filename, source, 0)
	if err != nil {
		return "", fmt.Errorf("parse directive file: %w", err)
	}

	var scan scanner.Scanner
	scan.Init(fset.File(file.Pos()), source, nil, 0)

	for {
		pos, tok, _ := scan.Scan()
		if tok == token.EOF {
			break
		}

		if fset.Position(pos).Line <= line {
			continue
		}

		if tok != token.TYPE {
			break
		}

		if name := structNameAt(file, pos); name != "" {
			return name, nil
		}

		break
	}

	return "", fmt.Errorf("cannot infer a single struct after %s:%d; %s", filename, line, hint)
}

func structNameAt(file *ast.File, pos token.Pos) string {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Pos() != pos {
			continue
		}

		if gen.Lparen.IsValid() || len(gen.Specs) != 1 {
			return ""
		}

		spec, ok := gen.Specs[0].(*ast.TypeSpec)
		if !ok || spec.Assign.IsValid() {
			return ""
		}

		if _, isStruct := spec.Type.(*ast.StructType); isStruct {
			return spec.Name.Name
		}

		return ""
	}

	return ""
}
