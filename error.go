package main

import "fmt"

type LoxError struct {
	Line    int
	Message string
}

func NewLoxError(line int, format string, data ...any) LoxError {
	return LoxError{
		Line:    line,
		Message: fmt.Sprintf(format, data...),
	}
}

func (e LoxError) Error() string {
	return fmt.Sprintf("[line %d]: %s", e.Line, e.Message)
}
