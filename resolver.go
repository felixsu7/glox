package main

import (
	"log"
)

type FunctionType int

const (
	FunctionNone FunctionType = iota
	FunctionYes  FunctionType = iota
)

type Resolver struct {
	interpreter     *Interpreter
	scopes          Stack[map[string]bool]
	currentFunction FunctionType
	latestError     error
}

func (r *Resolver) resolve(visitee any) {
	if expr, ok := visitee.(Expression); ok {
		expr.Accept(r)

		return
	}

	if stmt, ok := visitee.(Statement); ok {
		stmt.Accept(r)

		return
	}

	log.Fatalf("%#v is not either an expression or a statement!", visitee)
}

func (r *Resolver) resolveMany(stmts []Statement) {
	for _, stmt := range stmts {
		stmt.Accept(r)
	}
}

func (r *Resolver) beginScope() {
	r.scopes.Push(make(map[string]bool))
}

func (r *Resolver) endScope() {
	r.scopes.Pop()
}

func (r *Resolver) declare(name Token) {
	if r.scopes.IsEmpty() {
		return
	}

	scope := r.scopes.Peek()
	if _, exists := scope[name.Lexeme]; exists {
		return
	}

	scope[name.Lexeme] = false
}

func (r *Resolver) define(name Token) {
	if r.scopes.IsEmpty() {
		return
	}

	scope := r.scopes.Peek()
	scope[name.Lexeme] = true
}

func (r *Resolver) error(line int, format string, data ...any) {
	r.latestError = NewLoxError(line, format, data...)
}

func (r *Resolver) resolveLocal(expr Expression, name Token) {
	for i := len(r.scopes.Items) - 1; i >= 0; i-- {
		scope := r.scopes.Items[i]
		if _, exists := scope[name.Lexeme]; exists {
			r.interpreter.Resolve(expr, len(r.scopes.Items)-i-1)

			return
		}
	}
}

func (r *Resolver) resolveFunction(stmt FunctionStmt, ftype FunctionType) {
	enclosingFunction := r.currentFunction
	r.currentFunction = ftype
	r.beginScope()

	for _, param := range stmt.parameters {
		r.declare(param)
		r.define(param)
	}

	r.resolveMany(stmt.body)
	r.endScope()
	r.currentFunction = enclosingFunction
}

func (r *Resolver) VisitLiteralExpr(expr LiteralExpr) any {
	if fn, ok := expr.value.(LoxFunction); ok {
		r.resolveFunction(
			FunctionStmt{fn.declaration.name, fn.declaration.parameters, fn.declaration.body},
			FunctionYes,
		)
	}

	return nil
}

func (r *Resolver) VisitUnaryExpr(expr UnaryExpr) any {
	r.resolve(expr.right)

	return nil
}

func (r *Resolver) VisitBinaryExpr(expr BinaryExpr) any {
	r.resolve(expr.left)
	r.resolve(expr.right)

	return nil
}

func (r *Resolver) VisitGroupingExpr(expr GroupingExpr) any {
	r.resolve(expr.expression)

	return nil
}

func (r *Resolver) VisitManyExpr(exprs ManyExpr) any {
	for _, expr := range exprs.expressions {
		r.resolve(expr)
	}

	return nil
}

func (r *Resolver) VisitTernaryExpr(expr TernaryExpr) any {
	r.resolve(expr.condition)
	r.resolve(expr.middle)
	r.resolve(expr.right)

	return nil
}

func (r *Resolver) VisitVariableExpr(expr VariableExpr) any {
	value, exists := r.scopes.Peek()[expr.name.Lexeme]
	if !r.scopes.IsEmpty() && exists && !value {
		r.error(expr.name.Line, "can not read %s in its own initializer", expr.name.Lexeme)

		return nil
	}

	r.resolveLocal(expr, expr.name)

	return nil
}

func (r *Resolver) VisitAssignExpr(expr AssignExpr) any {
	r.resolve(expr.value)
	r.resolveLocal(expr, expr.name)

	return nil
}

func (r *Resolver) VisitLogicalExpr(expr LogicalExpr) any {
	r.resolve(expr.left)
	r.resolve(expr.right)

	return nil
}

func (r *Resolver) VisitCallExpr(expr CallExpr) any {
	r.resolve(expr.callee)

	for _, argument := range expr.arguments {
		r.resolve(argument)
	}

	return nil
}

func (r *Resolver) VisitExpressionStmt(stmt ExpressionStmt) any {
	r.resolve(stmt.expression)

	return nil
}

func (r *Resolver) VisitPrintStmt(stmt PrintStmt) any {
	r.resolve(stmt.expression)

	return nil
}

func (r *Resolver) VisitVarStmt(stmt VarStmt) any {
	r.declare(stmt.name)

	if stmt.initializer != nil {
		r.resolve(stmt.initializer)
	}

	r.define(stmt.name)

	return nil
}

func (r *Resolver) VisitBlockStmt(stmt BlockStmt) any {
	r.beginScope()
	r.resolveMany(stmt.statements)
	r.endScope()

	return nil
}

func (r *Resolver) VisitIfStmt(stmt IfStmt) any {
	r.resolve(stmt.condition)
	r.resolve(stmt.thenBranch)

	if stmt.elseBranch != nil {
		r.resolve(stmt.elseBranch)
	}

	return nil
}

func (r *Resolver) VisitWhileStmt(stmt WhileStmt) any {
	r.resolve(stmt.condition)
	r.resolve(stmt.body)

	return nil
}

func (r *Resolver) VisitBreakStmt(stmt BreakStmt) any {
	return nil
}

func (r *Resolver) VisitFunctionStmt(stmt FunctionStmt) any {
	r.declare(stmt.name)
	r.define(stmt.name)
	r.resolveFunction(stmt, FunctionYes)

	return nil
}

func (r *Resolver) VisitReturnStmt(stmt ReturnStmt) any {
	if r.currentFunction == FunctionNone {
		r.error(stmt.keyword.Line, "can not return from top-level code")

		return nil
	}

	if stmt.value != nil {
		r.resolve(stmt.value)
	}

	return nil
}
