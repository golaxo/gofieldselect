package gofieldselect

import (
	"reflect"
	"strings"

	"github.com/golaxo/gofieldselect/internal/lexer"
)

// GetWithReflection creates a new instance [T] with only the fields specified in [n].
// It goes, using reflection, through all the fields in the type [T] and if the field is exported
// and by either checking the JSON tag or the field name, setting a default value or the
// value that comes from the source.
//
//nolint:cyclop,exhaustive,gocognit,gocyclo,funlen // refactor later
func GetWithReflection[T any](n Node, source T) (T, error) {
	var zero T

	rv := reflect.ValueOf(source)
	if !rv.IsValid() {
		return zero, NewTypeNotValidError(reflect.Invalid)
	}

	rt := rv.Type()

	var (
		applySelection func(Node, reflect.Value, reflect.Value) error
		applyStruct    func(Node, reflect.Value, reflect.Value) error
	)

	applySelection = func(node Node, src, dst reflect.Value) error {
		if _, ok := node.(AllIdentifiers); ok {
			dst.Set(src)

			return nil
		}

		switch src.Kind() {
		case reflect.Struct:
			return applyStruct(node, src, dst)
		case reflect.Pointer:
			if src.IsNil() {
				return nil
			}

			dst.Set(reflect.New(src.Type().Elem()))

			return applySelection(node, src.Elem(), dst.Elem())
		case reflect.Slice:
			if src.IsNil() {
				return nil
			}

			result := reflect.MakeSlice(src.Type(), src.Len(), src.Len())
			for i := range src.Len() {
				if err := applySelection(node, src.Index(i), result.Index(i)); err != nil {
					return err
				}
			}

			dst.Set(result)

			return nil
		case reflect.Array:
			for i := range src.Len() {
				if err := applySelection(node, src.Index(i), dst.Index(i)); err != nil {
					return err
				}
			}

			return nil
		case reflect.Map:
			if src.IsNil() {
				return nil
			}

			result := reflect.MakeMapWithSize(src.Type(), src.Len())

			iter := src.MapRange()
			for iter.Next() {
				value := reflect.New(src.Type().Elem()).Elem()
				if err := applySelection(node, iter.Value(), value); err != nil {
					return err
				}

				result.SetMapIndex(iter.Key(), value)
			}

			dst.Set(result)

			return nil
		default:
			dst.Set(src)

			return nil
		}
	}

	applyStruct = func(node Node, src, dst reflect.Value) error {
		st := src.Type()
		for i := range st.NumField() {
			sf := st.Field(i)

			dv := dst.Field(i)
			if !dv.CanSet() {
				continue
			}

			// Determine a selection key: JSON tag (name part) or field name
			name := sf.Name
			if tag := sf.Tag.Get("json"); tag != "" {
				tagName := tag
				if idx := strings.Index(tagName, ","); idx >= 0 {
					tagName = tagName[:idx]
				}

				if tagName == "-" {
					// Unexported for JSON selection; fall back to skipping
					continue
				}

				if tagName != "" { // explicit empty means use field name
					name = tagName
				}
			}

			ident, ok := node.Contains(name)
			if !ok {
				continue
			}

			sv := src.Field(i)

			if ident.Child != nil {
				if err := applySelection(ident.Child, sv, dv); err != nil {
					return err
				}

				continue
			}

			dv.Set(sv)
		}

		return nil
	}

	switch rt.Kind() {
	case reflect.Pointer:
		// Expect pointer to struct
		if rt.Elem().Kind() != reflect.Struct {
			return zero, NewTypeNotValidError(rt.Kind())
		}
		// Create a new pointer and apply
		dst := reflect.New(rt.Elem())
		// If the node is AllIdentifiers, copy the whole value
		if _, ok := n.(AllIdentifiers); ok {
			if !rv.IsNil() {
				dst.Elem().Set(rv.Elem())
			}

			//nolint:errcheck // it's always T
			return dst.Interface().(T), nil
		}

		if rv.IsNil() {
			// Source is nil; return a new zero pointer (nil) because copying selected fields from nil is undefined.
			// Keep it nil to be consistent with zero value behavior.
			var nilPtr T

			return nilPtr, nil
		}

		if err := applySelection(n, rv.Elem(), dst.Elem()); err != nil {
			return zero, err
		}

		//nolint:errcheck // it's always T
		return dst.Interface().(T), nil
	case reflect.Struct:
		dst := reflect.New(rt).Elem()
		if err := applySelection(n, rv, dst); err != nil {
			return zero, err
		}

		//nolint:errcheck // it's always T
		return dst.Interface().(T), nil
	default:
		return zero, NewTypeNotValidError(rt.Kind())
	}
}

func Get[T any](n Node, fieldName string, originalValue T) T {
	_, ok := n.Contains(fieldName)
	if !ok {
		// return default value, for ptr nil, for non pointers zero value
		var zero T

		return zero
	}

	return originalValue
}

func Parse(fieldSelection string) (Node, error) {
	p := newParser(lexer.New(fieldSelection))

	n := p.parse()
	if len(p.Errors()) > 0 {
		return nil, NewParsingError(p.Errors())
	}

	return n, nil
}

// Select returns a copy of source with only the fields specified by fieldSelection.
// It uses reflection to apply the selection, and returns an error if parsing fails
// or source is not a struct or a pointer to a struct.
func Select[T any](fieldSelection string, source T) (T, error) {
	n, err := Parse(fieldSelection)
	if err != nil {
		var zero T

		return zero, err
	}

	return GetWithReflection(n, source)
}
