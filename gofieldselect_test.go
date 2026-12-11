package gofieldselect

import (
	"errors"
	"reflect"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/golaxo/gofieldselect/internal/lexer"
)

type Address struct {
	Street string `json:"street"`
	Number int    `json:"number"`
}

type User struct {
	Name     string  `json:"name"`
	Surname  string  `json:"surname"`
	Age      int     `json:"age"`
	Password string  `json:"-"`
	Address  Address `json:"address"`
}

type UserPtr struct {
	Name    string   `json:"name"`
	Surname string   `json:"surname"`
	Age     int      `json:"age"`
	Address *Address `json:"address"`
}

func TestApplyFromNode(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		fields string
		src    User
		want   User
	}{
		"flat fields": {
			fields: "name,surname",
			src: User{
				Name:    "John",
				Surname: "Doe",
				Age:     18,
				Address: Address{Street: "Main", Number: 42},
			},
			want: User{
				Name:    "John",
				Surname: "Doe",
			},
		},
		"ignore not allowed json": {
			fields: "password",
			src: User{
				Name:     "John",
				Surname:  "Doe",
				Password: "mysecret",
				Age:      18,
				Address:  Address{Street: "Main", Number: 42},
			},
			want: User{},
		},
		"nested fields": {
			fields: "address(street)",
			src: User{
				Name:    "John",
				Surname: "Doe",
				Age:     18,
				Address: Address{Street: "Example street", Number: 7},
			},
			want: User{
				Address: Address{Street: "Example street"},
			},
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

func TestApplyFromNodePtrField(t *testing.T) {
	t.Parallel()

	nodes := parse(t, "name,surname")

	src := UserPtr{
		Name:    "John",
		Surname: "Doe",
		Age:     18,
		Address: &Address{Street: "Main", Number: 42},
	}

	want := UserPtr{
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
		Addresses []Address           `json:"addresses"`
		Lookup    map[string]*Address `json:"lookup"`
		Fixed     [1]Address          `json:"fixed"`
	}

	nodes := parse(t, "addresses(street),lookup(street),fixed(street)")
	src := CollectionUser{
		Addresses: []Address{{Street: "Main", Number: 1}, {Street: "Oak", Number: 2}},
		Lookup:    map[string]*Address{"home": {Street: "Pine", Number: 3}},
		Fixed:     [1]Address{{Street: "Elm", Number: 4}},
	}
	want := CollectionUser{
		Addresses: []Address{{Street: "Main"}, {Street: "Oak"}},
		Lookup:    map[string]*Address{"home": {Street: "Pine"}},
		Fixed:     [1]Address{{Street: "Elm"}},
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

func TestApplyFromNodePointerInput(t *testing.T) {
	t.Parallel()

	nodes := parse(t, "name")
	src := &User{Name: "Alice", Age: 30}
	want := &User{Name: "Alice"}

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
