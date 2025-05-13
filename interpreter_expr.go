package main

import (
	"fmt"
	"math"
	"strings"
)

func (i *Interpreter) evaluate(expr Expression) any {
	if i.hadError {
		return nil
	}

	return expr.Accept(i)
}

func (i *Interpreter) VisitBinaryExpr(expr BinaryExpr) any {
	left := i.evaluate(expr.left)
	right := i.evaluate(expr.right)

	if isOneOfThem(
		expr.operator.Type,
		MINUS,
		SLASH,
		GREATER,
		GREATER_EQUAL,
		LESS,
		LESS_EQUAL,
	) {
		if err := checkNumberOperands(expr.operator, left, right); err != nil {
			i.error(err)

			return nil
		}
	}

	switch expr.operator.Type {
	case PLUS:
		return i.binaryPlusOperation(expr, left, right)
	case MINUS:
		return left.(float64) - right.(float64)
	case STAR:
		return i.binaryStarOperation(expr, left, right)
	case SLASH:
		if floated, ok := right.(float64); ok && floated == 0.0 {
			i.reportError(expr.operator, "division by zero")

			break
		}

		return left.(float64) / right.(float64)
	case GREATER:
		return left.(float64) > right.(float64)
	case GREATER_EQUAL:
		return left.(float64) >= right.(float64)
	case LESS:
		return left.(float64) < right.(float64)
	case LESS_EQUAL:
		return left.(float64) <= right.(float64)
	case BANG_EQUAL:
		return !isEqual(left, right)
	case EQUAL_EQUAL:
		return isEqual(left, right)
	case COMMA:
		return right
	default:
		i.reportError(expr.operator, "unknown operator: %q", expr.operator)
	}

	return nil
}

func (i *Interpreter) binaryPlusOperation(expr BinaryExpr, left, right any) any {
	floatedLeft, leftOkNumber := left.(float64)
	floatedRight, rightOkNumber := right.(float64)

	if leftOkNumber && rightOkNumber {
		return floatedLeft + floatedRight
	}

	stringedLeft, leftOkString := left.(string)
	stringedRight, rightOkString := right.(string)

	if leftOkString && rightOkString {
		return fmt.Sprintf("%s%s", stringedLeft, stringedRight)
	}

	if leftOkString && rightOkNumber {
		if _, fractional := math.Modf(floatedRight); fractional == 0.0 {
			return fmt.Sprintf("%s%.0f", stringedLeft, floatedRight)
		}

		return fmt.Sprintf("%s%f", stringedLeft, floatedRight)
	}

	if leftOkNumber && rightOkString {
		if _, fractional := math.Modf(floatedLeft); fractional == 0.0 {
			return fmt.Sprintf("%.0f%s", floatedLeft, stringedRight)
		}

		return fmt.Sprintf("%f%s", floatedLeft, stringedRight)
	}

	i.reportError(
		expr.operator,
		"both operands must be either strings or numbers: '%v' and '%v'",
		left,
		right,
	)

	return nil
}

func (i *Interpreter) binaryStarOperation(expr BinaryExpr, left, right any) any {
	floatedLeft, leftOkNumber := left.(float64)
	floatedRight, rightOkNumber := right.(float64)

	if leftOkNumber && rightOkNumber {
		return floatedLeft * floatedRight
	}

	stringedLeft, leftOkString := left.(string)
	stringedRight, rightOkString := right.(string)

	if leftOkString && rightOkNumber {
		return strings.Repeat(stringedLeft, int(floatedRight))
	}

	if leftOkNumber && rightOkString {
		return strings.Repeat(stringedRight, int(floatedLeft))
	}

	i.reportError(
		expr.operator,
		"both operands must be either strings or numbers but not both being strings: '%v' and '%v'",
		left,
		right,
	)

	return nil
}

func (i *Interpreter) VisitLiteralExpr(expr LiteralExpr) any {
	return expr.value
}

func (i *Interpreter) VisitGroupingExpr(expr GroupingExpr) any {
	return i.evaluate(expr.expression)
}

func (i *Interpreter) VisitUnaryExpr(expr UnaryExpr) any {
	right := i.evaluate(expr.right)

	switch expr.operator.Type {
	case MINUS:
		return -right.(float64)
	case BANG:
		return !isTruthy(right)
	default:
		i.reportError(expr.operator, "unknown operator: %q", expr.operator)
	}

	return nil
}

func (i *Interpreter) VisitVariableExpr(expr VariableExpr) any {
	return i.LookUpVariable(expr.name, expr)
}

func (i *Interpreter) VisitManyExpr(exprs ManyExpr) any {
	var latest any
	for _, expr := range exprs.expressions {
		latest = i.evaluate(expr)
	}

	return latest
}

func (i *Interpreter) VisitTernaryExpr(expr TernaryExpr) any {
	if isTruthy(i.evaluate(expr.condition)) {
		return i.evaluate(expr.middle)
	}

	return i.evaluate(expr.right)
}

func (i *Interpreter) VisitAssignExpr(expr AssignExpr) any {
	value := i.evaluate(expr.value)

	distance, exists := i.locals[expr]

	var err error

	if exists {
		i.environment.AssignAt(distance, expr.name, value)
	} else {
		err = i.globals.Assign(expr.name, value)
	}

	if err != nil {
		i.error(err)

		return nil
	}

	return value
}

func (i *Interpreter) VisitLogicalExpr(expr LogicalExpr) any {
	left := i.evaluate(expr.left)

	if expr.operator.Type == OR {
		if isTruthy(left) {
			return left
		}
	} else {
		if !isTruthy(left) {
			return left
		}
	}

	return i.evaluate(expr.right)
}

func (i *Interpreter) VisitCallExpr(expr CallExpr) any {
	callee := i.evaluate(expr.callee)

	function, ok := callee.(LoxCallable)
	if !ok {
		i.reportError(expr.paren, "%s is not callable", stringify(callee))

		return nil
	}

	arguments := make([]any, 0)

	for _, argument := range expr.arguments {
		arguments = append(arguments, i.evaluate(argument))
	}

	if len(arguments) != function.Arity() {
		i.reportError(
			expr.paren,
			"%s expected %d argument but got %d instead",
			function.String(),
			function.Arity(),
			len(arguments),
		)

		return nil
	}

	returned := function.Call(i, arguments)

	if unwrapped, ok := returned.(WrappedReturn); ok {
		return unwrapped.value
	}

	return returned
}

func (i *Interpreter) VisitGetExpr(expr GetExpr) any {
	object := i.evaluate(expr.object)
	if instance, ok := object.(LoxInstance); ok {
		return instance.Get(i, expr.name)
	}

	i.reportError(expr.name, "only instances have properties")

	return nil
}

func (i *Interpreter) VisitSetExpr(expr SetExpr) any {
	object := i.evaluate(expr.object)

	if instance, ok := object.(LoxInstance); ok {
		value := i.evaluate(expr.value)
		instance.Set(i, expr.name, value)

		return value
	}

	i.reportError(expr.name, "only instances have fields")

	return nil
}
