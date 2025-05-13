package main

import (
	"fmt"
	"math"
	"slices"
)

func isDigit(c rune) bool {
	return c >= '0' && c <= '9'
}

func isAlpha(c rune) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		c == '_'
}

func isAlphanumeric(c rune) bool {
	return isAlpha(c) || isDigit(c)
}

func isEqual(a, b any) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil {
		return false
	}

	return a == b
}

func isTruthy(object any) bool {
	if object == nil {
		return false
	}

	if b, ok := object.(bool); ok {
		return b
	}

	if s, ok := object.(string); ok {
		return len(s) > 0
	}

	if f, ok := object.(float64); ok {
		return -1e-13 < f && f > 1e-13
	}

	return true
}

func isOneOfThem[T comparable](choice T, choices ...T) bool {
	return slices.Contains(choices, choice)
}

func stringify(value any) string {
	if stringed, ok := value.(string); ok {
		return stringed
	}

	if floated, ok := value.(float64); ok {
		if _, fractional := math.Modf(floated); fractional == 0.0 {
			return fmt.Sprintf("%.0f", floated)
		}

		return fmt.Sprintf("%f", floated)
	}

	if stringable, ok := value.(LoxClass); ok {
		return stringable.String()
	}

	if stringable, ok := value.(LoxInstance); ok {
		return stringable.String()
	}

	return "<unrepresentable>"
}

func getZero[T any]() T {
	var result T

	return result
}
