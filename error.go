package main

import "fmt"

type LoxError struct {
	Line    int
	Column  int
	Where   string
	Message string
}

func NewLoxError(where string, token Token, format string, data ...any) LoxError {
	return LoxError{
		Line:    token.Line,
		Column:  token.Column,
		Where:   where,
		Message: fmt.Sprintf(format, data...),
	}
}

func (e LoxError) Error() string {
	return fmt.Sprintf("[%s, line %d:%d]: %s", e.Where, e.Line, e.Column, e.Message)
}
