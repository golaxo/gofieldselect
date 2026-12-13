package main

import (
	"reflect"
	"testing"

	"github.com/golaxo/gofieldselect"
)

func TestSelectUser(t *testing.T) {
	fields, err := gofieldselect.Parse("name,address(street)")
	if err != nil {
		t.Fatal(err)
	}

	src := User{Name: "John", Age: 18, Address: &Address{Street: "Main", Number: 42}}
	want := User{Name: "John", Address: &Address{Street: "Main"}}
	if got := src.SelectFields(fields); !reflect.DeepEqual(got, want) {
		t.Errorf("SelectFields() = %#v; want %#v", got, want)
	}
	if got := (&src).SelectFields(fields); !reflect.DeepEqual(got, want) {
		t.Errorf("pointer SelectFields() = %#v; want %#v", got, want)
	}
}
