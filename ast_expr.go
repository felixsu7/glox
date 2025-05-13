package main

type LiteralExpr struct {
	value any
}

type UnaryExpr struct {
	operator Token
	right    Expression
}

type BinaryExpr struct {
	left     Expression
	operator Token
	right    Expression
}

type GroupingExpr struct {
	expression Expression
}

type ManyExpr struct {
	expressions []Expression
}

type TernaryExpr struct {
	condition Expression
	middle    Expression
	right     Expression
}

type VariableExpr struct {
	name Token
}

type AssignExpr struct {
	name  Token
	value Expression
}

type LogicalExpr struct {
	left     Expression
	operator Token
	right    Expression
}

type CallExpr struct {
	callee    Expression
	paren     Token
	arguments []Expression
}

type GetExpr struct {
	object Expression
	name   Token
}

type SetExpr struct {
	name   Token
	object Expression
	value  Expression
}

type ExprVisitor interface {
	VisitLiteralExpr(LiteralExpr) any
	VisitUnaryExpr(UnaryExpr) any
	VisitBinaryExpr(BinaryExpr) any
	VisitGroupingExpr(GroupingExpr) any
	VisitManyExpr(ManyExpr) any
	VisitTernaryExpr(TernaryExpr) any
	VisitVariableExpr(VariableExpr) any
	VisitAssignExpr(AssignExpr) any
	VisitLogicalExpr(LogicalExpr) any
	VisitCallExpr(CallExpr) any
	VisitGetExpr(GetExpr) any
	VisitSetExpr(SetExpr) any
}

func (e LiteralExpr) Accept(v ExprVisitor) any {
	return v.VisitLiteralExpr(e)
}

func (e UnaryExpr) Accept(v ExprVisitor) any {
	return v.VisitUnaryExpr(e)
}

func (e BinaryExpr) Accept(v ExprVisitor) any {
	return v.VisitBinaryExpr(e)
}

func (e GroupingExpr) Accept(v ExprVisitor) any {
	return v.VisitGroupingExpr(e)
}

func (e ManyExpr) Accept(v ExprVisitor) any {
	return v.VisitManyExpr(e)
}

func (e TernaryExpr) Accept(v ExprVisitor) any {
	return v.VisitTernaryExpr(e)
}

func (e VariableExpr) Accept(v ExprVisitor) any {
	return v.VisitVariableExpr(e)
}

func (e AssignExpr) Accept(v ExprVisitor) any {
	return v.VisitAssignExpr(e)
}

func (e LogicalExpr) Accept(v ExprVisitor) any {
	return v.VisitLogicalExpr(e)
}

func (e CallExpr) Accept(v ExprVisitor) any {
	return v.VisitCallExpr(e)
}

func (e GetExpr) Accept(v ExprVisitor) any {
	return v.VisitGetExpr(e)
}

func (e SetExpr) Accept(v ExprVisitor) any {
	return v.VisitSetExpr(e)
}

type Expression interface {
	Accept(ExprVisitor) any
}
