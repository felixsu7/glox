package main

type Program struct {
	statements []Statement
}

type ExpressionStmt struct {
	expression Expression
}

type PrintStmt struct {
	expression Expression
}

type VarStmt struct {
	name        Token
	initializer Expression
}

type BlockStmt struct {
	statements []Statement
}

type IfStmt struct {
	condition  Expression
	thenBranch Statement
	elseBranch Statement
}

type WhileStmt struct {
	condition Expression
	body      Statement
}

type BreakStmt struct{}

type FunctionStmt struct {
	name       Token
	parameters []Token
	body       []Statement
}

type ReturnStmt struct {
	keyword Token
	value   Expression
}

type ClassStmt struct {
	name    Token
	methods []FunctionStmt
}

type StmtVisitor interface {
	VisitExpressionStmt(ExpressionStmt) any
	VisitPrintStmt(PrintStmt) any
	VisitVarStmt(VarStmt) any
	VisitBlockStmt(BlockStmt) any
	VisitIfStmt(IfStmt) any
	VisitWhileStmt(WhileStmt) any
	VisitBreakStmt(BreakStmt) any
	VisitFunctionStmt(FunctionStmt) any
	VisitReturnStmt(ReturnStmt) any
	VisitClassStmt(ClassStmt) any
}

func (s ExpressionStmt) Accept(v StmtVisitor) any {
	return v.VisitExpressionStmt(s)
}

func (s PrintStmt) Accept(v StmtVisitor) any {
	return v.VisitPrintStmt(s)
}

func (s VarStmt) Accept(v StmtVisitor) any {
	return v.VisitVarStmt(s)
}

func (s BlockStmt) Accept(v StmtVisitor) any {
	return v.VisitBlockStmt(s)
}

func (s IfStmt) Accept(v StmtVisitor) any {
	return v.VisitIfStmt(s)
}

func (s WhileStmt) Accept(v StmtVisitor) any {
	return v.VisitWhileStmt(s)
}

func (s BreakStmt) Accept(v StmtVisitor) any {
	return v.VisitBreakStmt(s)
}

func (s FunctionStmt) Accept(v StmtVisitor) any {
	return v.VisitFunctionStmt(s)
}

func (s ReturnStmt) Accept(v StmtVisitor) any {
	return v.VisitReturnStmt(s)
}

func (s ClassStmt) Accept(v StmtVisitor) any {
	return v.VisitClassStmt(s)
}

type Statement interface {
	Accept(StmtVisitor) any
}
