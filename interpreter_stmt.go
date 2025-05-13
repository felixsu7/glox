package main

import "fmt"

type WrappedReturn struct {
	value any
}

func (i *Interpreter) execute(stmt Statement) any {
	if i.hadError {
		return nil
	}

	return stmt.Accept(i)
}

func (i *Interpreter) executeBlock(statements []Statement, environment Environment) any {
	previous := i.environment
	i.environment = environment

	for _, stmt := range statements {
		returned := i.execute(stmt)
		if _, ok := returned.(WrappedReturn); ok {
			i.environment = previous

			return returned
		}
	}

	i.environment = previous

	return nil
}

func (i *Interpreter) VisitPrintStmt(stmt PrintStmt) any {
	value := i.evaluate(stmt.expression)

	if i.hadError {
		return nil
	}

	fmt.Println(stringify(value))

	return nil
}

func (i *Interpreter) VisitExpressionStmt(stmt ExpressionStmt) any {
	value := i.evaluate(stmt.expression)

	if i.hadError {
		return nil
	}

	if i.echoExpr {
		fmt.Println(stringify(value))
	}

	return value
}

func (i *Interpreter) VisitVarStmt(stmt VarStmt) any {
	if i.environment.Exists(stmt.name) {
		i.reportError(stmt.name, "%q has been already declared", stmt.name.Lexeme)

		return nil
	}

	var value any
	if stmt.initializer != nil {
		value = i.evaluate(stmt.initializer)
	}

	if i.hadError {
		return nil
	}

	if i.echoExpr {
		fmt.Println(stringify(value))
	}

	i.environment.Define(stmt.name.Lexeme, value)

	return nil
}

func (i *Interpreter) VisitBlockStmt(stmt BlockStmt) any {
	return i.executeBlock(stmt.statements, NewEnvironmentWithEnclosing(i.environment))
}

func (i *Interpreter) VisitIfStmt(stmt IfStmt) any {
	condition := isTruthy(i.evaluate(stmt.condition))
	if condition {
		return i.execute(stmt.thenBranch)
	} else if stmt.elseBranch != nil {
		return i.execute(stmt.elseBranch)
	}

	return nil
}

func (i *Interpreter) VisitWhileStmt(stmt WhileStmt) any {
	i.loopDepth++

	thisLoopDepth := i.loopDepth
	for isTruthy(i.evaluate(stmt.condition)) {
		if thisLoopDepth > i.loopDepth {
			return nil
		}

		value := i.execute(stmt.body)
		if _, ok := value.(WrappedReturn); ok {
			i.loopDepth--

			return value
		}
	}

	i.loopDepth--

	return nil
}

func (i *Interpreter) VisitBreakStmt(stmt BreakStmt) any {
	if i.loopDepth > 0 {
		i.loopDepth--
	}

	return nil
}

func (i *Interpreter) VisitFunctionStmt(stmt FunctionStmt) any {
	function := LoxFunction{declaration: stmt, closure: i.environment}
	i.environment.Define(stmt.name.Lexeme, function)

	return nil
}

func (i *Interpreter) VisitReturnStmt(stmt ReturnStmt) any {
	if stmt.value != nil {
		return WrappedReturn{value: i.evaluate(stmt.value)}
	}

	return WrappedReturn{value: nil}
}

func (i *Interpreter) VisitClassStmt(stmt ClassStmt) any {
	i.environment.Define(stmt.name.Lexeme, nil)

	class := LoxClass{name: stmt.name}
	if err := i.environment.Assign(stmt.name, class); err != nil {
		i.error(err)

		return nil
	}

	return nil
}
