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

/*
	func checkNumberOperand(operator Token, operand any) error {
		if _, ok := operand.(float64); ok {
			return nil
		}

		return NewLoxError(operator.Line, "operand must be a number: %v", operand)
	}
*/
func checkNumberOperands(operator Token, left, right any) error {
	_, okLeft := left.(float64)
	_, okRight := right.(float64)

	if okLeft && okRight {
		return nil
	}

	return NewLoxError(
		operator.Line,
		"both operands must be numbers: %s and %s",
		stringify(left),
		stringify(right),
	)
}

func isOneOfThem[T comparable](choice T, choices ...T) bool {
	return slices.Contains(choices, choice)
}

func stringify(value any) string {
	if _, ok := value.(string); ok {
		value = fmt.Sprintf("\"%s\"", value)
	}

	if floated, ok := value.(float64); ok {
		if _, fractional := math.Modf(floated); fractional == 0.0 {
			return fmt.Sprintf("%.0f", floated)
		}

		return fmt.Sprintf("%f", floated)
	}

	return fmt.Sprint(value)
}

func getZero[T any]() T {
	var result T

	return result
}
