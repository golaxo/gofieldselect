package gofieldselect

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

var (
	_ error = new(ParsingError)

	ErrExpectedIdentifier                 = errors.New("expected identifier")
	ErrMissingSeparatorBetweenIdentifiers = errors.New("missing separator between identifiers")
	ErrExpectedClosingParenthesis         = errors.New("expected closing parenthesis")
	ErrUnexpectedClosingParenthesis       = errors.New("unexpected closing parenthesis")
)

type (
	ParsingError struct {
		errSlice []error
	}

	ParseError struct {
		Cause    error
		Token    string
		Position int
	}

	TypeNotValidError struct {
		kind reflect.Kind
	}
)

func NewParsingError(errSlice []error) ParsingError {
	return ParsingError{errSlice: errSlice}
}

func (pe ParsingError) Error() string {
	ss := make([]string, len(pe.errSlice))
	for i, e := range pe.errSlice {
		ss[i] = e.Error()
	}

	return strings.Join(ss, ",")
}

func (pe ParsingError) Unwrap() []error {
	return pe.errSlice
}

func (e ParseError) Error() string {
	found := fmt.Sprintf("%q", e.Token)
	if e.Token == "" {
		found = "end of input"
	}

	return fmt.Sprintf("%v at byte %d, got %s", e.Cause, e.Position, found)
}

func (e ParseError) Unwrap() error {
	return e.Cause
}

func NewTypeNotValidError(kind reflect.Kind) TypeNotValidError {
	return TypeNotValidError{kind: kind}
}

func (e TypeNotValidError) Error() string {
	return fmt.Sprintf("Kind must be a struct or pointer to struct, got %q", e.kind)
}
