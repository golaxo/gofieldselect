package gofieldselect

import (
	"errors"
	"strings"
	"testing"

	"github.com/golaxo/gofieldselect/internal/lexer"
)

func TestParseEmpty(t *testing.T) {
	t.Parallel()

	input := ""
	p := newParser(lexer.New(input))
	node := p.parse()

	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected errors: %v", p.Errors())
	}

	if _, ok := node.(AllIdentifiers); !ok {
		t.Fatalf("expected node to be AllIdentifiers, got %T", node)
	}
}

func TestParseNested(t *testing.T) {
	t.Parallel()

	input := "id,name,address(street,number),age"
	p := newParser(lexer.New(input))
	node := p.parse()

	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected errors: %v", p.Errors())
	}

	identifiers, ok := node.(Identifiers)
	if !ok {
		t.Fatalf("expected nodes to be Identifiers, got %T", node)
	}

	if len(identifiers) != 4 {
		t.Fatalf("expected 4 top-level nodes, got %d", len(identifiers))
	}

	assertIdent(t, identifiers[0], "id")
	assertIdent(t, identifiers[1], "name")

	// address(street,number)
	addr := identifiers[2]
	if addr.Value != "address" {
		t.Fatalf("expected third ident 'address', got %q", addr.Value)
	}

	addressChildren, ok := addr.Child.(Identifiers)
	if !ok {
		t.Fatalf("expected children to be Identifiers, got %T", addr.Child)
	}

	assertIdent(t, addr, "address")
	assertIdent(t, addressChildren[0], "street")
	assertIdent(t, addressChildren[1], "number")
	assertIdent(t, identifiers[3], "age")
}

func TestParseWhitespace(t *testing.T) {
	t.Parallel()

	input := "  id ,  name , address ( street , number ) , age  "
	p := newParser(lexer.New(input))
	nodes := p.parse()

	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected errors: %v", p.Errors())
	}

	identifiers, ok := nodes.(Identifiers)
	if !ok {
		t.Fatalf("expected nodes to be Identifiers, got %T", nodes)
	}

	if len(identifiers) != 4 {
		t.Fatalf("expected 4 top-level nodes, got %d", len(identifiers))
	}
}

func TestParseJSONKeyChars(t *testing.T) {
	t.Parallel()

	input := "my-name,1,#"
	p := newParser(lexer.New(input))
	nodes := p.parse()

	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected errors: %v", p.Errors())
	}

	identifiers, ok := nodes.(Identifiers)
	if !ok {
		t.Fatalf("expected nodes to be Identifiers, got %T", nodes)
	}

	if len(identifiers) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(identifiers))
	}

	assertIdent(t, identifiers[0], "my-name")
	assertIdent(t, identifiers[1], "1")
	assertIdent(t, identifiers[2], "#")
}

func TestParseEmptyParenthesis(t *testing.T) {
	t.Parallel()

	input := "id,name,address()"
	p := newParser(lexer.New(input))
	nodes := p.parse()

	if len(p.Errors()) != 0 {
		t.Fatalf("unexpected errors: %v", p.Errors())
	}

	identifiers, ok := nodes.(Identifiers)
	if !ok {
		t.Fatalf("expected nodes to be Identifiers, got %T", nodes)
	}

	if len(identifiers) != 3 {
		t.Fatalf("expected 3 top-level nodes, got %d", len(identifiers))
	}
}

func TestParseNotClosingParenthesis(t *testing.T) {
	t.Parallel()

	input := "id,name,address(street,number"
	p := newParser(lexer.New(input))
	_ = p.parse()

	if len(p.Errors()) != 1 {
		t.Fatal("expecting an error")
	}
}

func TestParseErrorIncludesPositionAndUnexpectedToken(t *testing.T) {
	t.Parallel()

	_, err := Parse("name,,age")
	if !errors.Is(err, ErrExpectedIdentifier) {
		t.Fatalf("expected ErrExpectedIdentifier, got %v", err)
	}

	if !strings.Contains(err.Error(), "at byte 5, got \",\"") {
		t.Fatalf("expected error location and token, got %q", err)
	}
}

func TestParseErrorIncludesEndOfInput(t *testing.T) {
	t.Parallel()

	_, err := Parse("address(street")
	if !errors.Is(err, ErrExpectedClosingParenthesis) {
		t.Fatalf("expected ErrExpectedClosingParenthesis, got %v", err)
	}

	if !strings.Contains(err.Error(), "at byte 14, got end of input") {
		t.Fatalf("expected end-of-input location, got %q", err)
	}
}

func assertIdent(t *testing.T, ident Identifier, want string) {
	t.Helper()

	if ident.Value != want {
		t.Fatalf("expected ident value %q, got %q", want, ident.Value)
	}
}
