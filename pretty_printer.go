package main

/*
import (
	"fmt"
	"strings"
)

type PrettyPrinter struct{}

func (p PrettyPrinter) Print(expr Expression) string {
	return fmt.Sprint(expr.Accept(p))
}

func (p PrettyPrinter) VisitLiteralExpr(expr LiteralExpr) any {
	if expr.value == nil {
		return "nil"
	}

	if floated, ok := expr.value.(float64); ok {
		return fmt.Sprintf("%f", floated)
	}

	return fmt.Sprintf("\"%s\"", expr.value)
}

func (p PrettyPrinter) VisitUnaryExpr(expr UnaryExpr) any {
	return p.parenthesize(expr.operator.Lexeme, expr.right)
}

func (p PrettyPrinter) VisitBinaryExpr(expr BinaryExpr) any {
	return p.parenthesize(expr.operator.Lexeme, expr.left, expr.right)
}

func (p PrettyPrinter) VisitGroupingExpr(expr GroupingExpr) any {
	return p.parenthesize("grouping", expr.expression)
}

func (p PrettyPrinter) VisitManyExpr(expr ManyExpr) any {
	return p.parenthesize("many", expr.expressions...)
}

func (p PrettyPrinter) VisitTernaryExpr(expr TernaryExpr) any {
	return p.parenthesize("ternary", expr.condition, expr.middle, expr.right)
}

func (p PrettyPrinter) VisitVariableExpr(expr VariableExpr) any {
	return p.parenthesize("variable", expr)
}

func (p PrettyPrinter) VisitAssignExpr(expr AssignExpr) any {
	return p.parenthesize("assign", expr)
}

func (p PrettyPrinter) VisitLogicalExpr(expr LogicalExpr) any {
	return p.parenthesize("logical", expr.left, expr.right)
}

func (p PrettyPrinter) parenthesize(name string, exprs ...Expression) string {
	sb := strings.Builder{}
	sb.WriteString("(")
	sb.WriteString(name)

	for _, expr := range exprs {
		sb.WriteString(" ")

		if expr != nil {
			sb.WriteString(fmt.Sprint(expr.Accept(p)))
		} else {
			sb.WriteString("<<nil>>")
		}
	}

	sb.WriteString(")")

	return sb.String()
}
*/
