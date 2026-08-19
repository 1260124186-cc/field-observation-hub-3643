package service

import "fmt"

type Error struct {
	Kind    string
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

func Invalid(message string) error {
	return &Error{Kind: "invalid", Message: message}
}

func Missing(resource, id string) error {
	return &Error{Kind: "missing", Message: fmt.Sprintf("%s %s was not found", resource, id)}
}

func Conflict(message string) error {
	return &Error{Kind: "conflict", Message: message}
}

func KindOf(err error) string {
	if typed, ok := err.(*Error); ok {
		return typed.Kind
	}
	return "internal"
}
