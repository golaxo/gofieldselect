package gofieldselect

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/golaxo/gofieldselect/internal/lexer"
)

type address struct {
	Street string `json:"street"`
	Number int    `json:"number"`
}

func TestApplyFromNode(t *testing.T) {
	t.Parallel()

	type user struct {
		Name     string  `json:"name"`
		Surname  string  `json:"surname"`
		Age      int     `json:"age"`
		Password string  `json:"-"`
		Address  address `json:"address"`
	}

	tests := map[string]struct {
		fields string
		src    any
		want   any
	}{
		"flat fields": {
			fields: "name,surname",
			src: user{
				Name:    "John",
				Surname: "Doe",
				Age:     18,
				Address: address{Street: "Main", Number: 42},
			},
			want: user{
				Name:    "John",
				Surname: "Doe",
			},
		},
		"ignore not allowed json": {
			fields: "password",
			src: user{
				Name:     "John",
				Surname:  "Doe",
				Password: "mysecret",
				Age:      18,
				Address:  address{Street: "Main", Number: 42},
			},
			want: user{},
		},
		"nested fields": {
			fields: "address(street)",
			src: user{
				Name:    "John",
				Surname: "Doe",
				Age:     18,
				Address: address{Street: "Example street", Number: 7},
			},
			want: user{
				Address: address{Street: "Example street"},
			},
		},
		"using pointers": {
			fields: "name",
			src:    &user{Name: "Alice", Age: 30},
			want:   &user{Name: "Alice"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			nodes := parse(t, tc.fields)

			got, err := GetWithReflection(nodes, tc.src)
			if err != nil {
				t.Fatalf("WithReflection returned error: %v", err)
			}

			if !cmp.Equal(got, tc.want) {
				t.Errorf("GetWithReflection = %+v; want %+v", got, tc.want)
			}
		})
	}
}

func TestSelect(t *testing.T) {
	t.Parallel()

	type user struct {
		Name    string  `json:"name"`
		Age     int     `json:"age"`
		Address address `json:"address"`
	}

	src := user{
		Name:    "John",
		Age:     18,
		Address: address{Street: "Main", Number: 42},
	}
	want := user{
		Name:    "John",
		Address: address{Street: "Main"},
	}

	got, err := Select("name,address(street)", src)
	if err != nil {
		t.Fatalf("Select returned error: %v", err)
	}

	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("Select() mismatch (-want +got):\n%s", diff)
	}
}

func TestSelectInvalidSelection(t *testing.T) {
	t.Parallel()

	_, err := Select("name(", struct{ Name string }{Name: "John"})
	if err == nil {
		t.Fatal("Select() error = nil; want parse error")
	}

	var parseErr ParsingError
	if !errors.As(err, &parseErr) {
		t.Errorf("Select() error = %T; want ParsingError", err)
	}
}

func TestApplyFromNodePtrField(t *testing.T) {
	t.Parallel()

	type userPtr struct {
		Name    string   `json:"name"`
		Surname string   `json:"surname"`
		Age     int      `json:"age"`
		Address *address `json:"address"`
	}

	nodes := parse(t, "name,surname")

	src := userPtr{
		Name:    "John",
		Surname: "Doe",
		Age:     18,
		Address: &address{Street: "Main", Number: 42},
	}

	want := userPtr{
		Name:    src.Name,
		Surname: src.Surname,
	}

	got, err := GetWithReflection(nodes, src)
	if err != nil {
		t.Fatalf("WithReflection returned error: %v", err)
	}

	if !cmp.Equal(got, want) {
		t.Errorf("GetWithReflection() = %+v; want %+v", got, want)
	}
}

func TestApplyFromNodeCollections(t *testing.T) {
	t.Parallel()

	type CollectionUser struct {
		Addresses []address           `json:"addresses"`
		Lookup    map[string]*address `json:"lookup"`
		Fixed     [1]address          `json:"fixed"`
	}

	nodes := parse(t, "addresses(street),lookup(street),fixed(street)")
	src := CollectionUser{
		Addresses: []address{{Street: "Main", Number: 1}, {Street: "Oak", Number: 2}},
		Lookup:    map[string]*address{"home": {Street: "Pine", Number: 3}},
		Fixed:     [1]address{{Street: "Elm", Number: 4}},
	}
	want := CollectionUser{
		Addresses: []address{{Street: "Main"}, {Street: "Oak"}},
		Lookup:    map[string]*address{"home": {Street: "Pine"}},
		Fixed:     [1]address{{Street: "Elm"}},
	}

	got, err := GetWithReflection(nodes, src)
	if err != nil {
		t.Fatalf("GetWithReflection returned error: %v", err)
	}

	if diff := cmp.Diff(got, want); diff != "" {
		t.Errorf("GetWithReflection() mismatch (-want +got):\n%s", diff)
	}
}

func TestApplyFromNodeFieldNameWhenNoJSONTag(t *testing.T) {
	t.Parallel()

	type S struct {
		Foo string
		Bar int
	}

	nodes := parse(t, "Foo")
	src := S{Foo: "x", Bar: 3}
	want := S{Foo: "x"}

	got, err := GetWithReflection(nodes, src)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	if !cmp.Equal(got, want) {
		t.Errorf("GetWithReflection() = %+v; want %+v", got, want)
	}
}

func TestApplyFromNodeNonStructError(t *testing.T) {
	t.Parallel()

	nodes := parse(t, "name")
	_, err := GetWithReflection(nodes, 5)

	wantErr := TypeNotValidError{
		kind: reflect.Int,
	}
	if !errors.As(err, &wantErr) {
		t.Fatalf("expected error for non-struct input")
	}

	if !cmp.Equal(err, wantErr, cmpopts.EquateErrors()) {
		t.Errorf("expected kind to be int; got %q", wantErr.kind)
	}
}

func TestApplyFromNodeNilInterfaceError(t *testing.T) {
	t.Parallel()

	nodes := parse(t, "name")

	var source any

	_, err := GetWithReflection(nodes, source)

	var typeErr TypeNotValidError
	if !errors.As(err, &typeErr) {
		t.Fatalf("GetWithReflection() error = %v; want TypeNotValidError", err)
	}

	if typeErr.kind != reflect.Invalid {
		t.Errorf("GetWithReflection() error kind = %q; want %q", typeErr.kind, reflect.Invalid)
	}
}

// Helper to parse a selection string into nodes.
func parse(t *testing.T, sel string) Node {
	t.Helper()

	p := newParser(lexer.New(sel))

	node := p.parse()
	if len(p.Errors()) != 0 {
		t.Errorf("unexpected parse errors: %v", p.Errors())
	}

	return node
}
