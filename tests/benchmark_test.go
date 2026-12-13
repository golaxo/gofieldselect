package tests

import (
	"testing"

	"github.com/golaxo/gofieldselect"
)

type user struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
	Age     int    `json:"age"`
}

type address struct {
	Street string `json:"street"`
	Number int    `json:"number"`
}

type userWithAddress struct {
	Name    string  `json:"name"`
	Address address `json:"address"`
}

type user2 struct {
	Name    *string `json:"name,omitempty"`
	Surname *string `json:"surname,omitempty"`
	Age     *int    `json:"age,omitempty"`
}

//nolint:gochecknoglobals // https://dave.cheney.net/2013/06/30/how-to-write-benchmarks-in-go
var (
	benchmarkNode gofieldselect.Node
	other         user
	other2        user2
	other3        userWithAddress
)

func BenchmarkParse(b *testing.B) {
	for _, selection := range []struct {
		name   string
		fields string
	}{
		{name: "empty", fields: ""},
		{name: "flat", fields: "name,surname,age"},
		{name: "nested", fields: "name,address(street,number)"},
	} {
		b.Run(selection.name, func(b *testing.B) {
			b.ReportAllocs()

			for range b.N {
				node, err := gofieldselect.Parse(selection.fields)
				if err != nil {
					b.Fatal(err)
				}

				benchmarkNode = node
			}
		})
	}
}

func BenchmarkGetWithReflection(b *testing.B) {
	u := user{
		Name:    "John",
		Surname: "Doe",
		Age:     20,
	}

	fields, err := gofieldselect.Parse("name")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for range b.N {
		other, err = gofieldselect.GetWithReflection(fields, u)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetWithReflectionNested(b *testing.B) {
	u := userWithAddress{
		Name:    "John",
		Address: address{Street: "Main Street", Number: 42},
	}

	fields, err := gofieldselect.Parse("name,address(street)")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for range b.N {
		other3, err = gofieldselect.GetWithReflection(fields, u)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGet(b *testing.B) {
	u := user{
		Name:    "John",
		Surname: "Doe",
		Age:     20,
	}

	fields, err := gofieldselect.Parse("name")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()

	for range b.N {
		other2 = user2{
			Name:    gofieldselect.Get(fields, "name", &u.Name),
			Surname: gofieldselect.Get(fields, "name", &u.Surname),
			Age:     gofieldselect.Get(fields, "name", &u.Age),
		}
	}
}
