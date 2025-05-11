package main

import (
	"time"
)

type Interpreter struct {
	environment Environment
	globals     Environment
	locals      map[Expression]int
	loopDepth   int

	hadError   bool
	errorStack []error
	echoExpr   bool
}

func NewInterpreter() Interpreter {
	i := Interpreter{}
	i.errorStack = make([]error, 0)
	i.globals = NewEnvironment()
	i.locals = make(map[Expression]int)

	i.defineGlobals()

	i.environment = i.globals

	return i
}

func (i *Interpreter) defineGlobals() {
	i.defineGlobal("time", NewNativeFunction("time", 0, func(i *Interpreter, a []any) any {
		return float64(time.Now().UnixMilli() / 1000.0)
	}))
}

func (i *Interpreter) defineGlobal(name string, data any) {
	i.globals.variables[name] = data
}

func (i *Interpreter) Interpret(prog Program) []error {
	for _, stmt := range prog.statements {
		i.execute(stmt)

		if i.hadError {
			return i.errorStack
		}
	}

	return nil
}

func (i *Interpreter) reportError(token Token, format string, data ...any) {
	i.error(NewLoxError("interpreter", token, format, data...))
}

func (i *Interpreter) error(err error) {
	i.hadError = true
	i.errorStack = append(i.errorStack, err)
}

func (i *Interpreter) Resolve(expr Expression, depth int) {
	i.locals[expr] = depth
}

func (i *Interpreter) LookUpVariable(name Token, expr Expression) any {
	distance, ok := i.locals[expr]
	if ok {
		return i.environment.GetAt(distance, name.Lexeme)
	}

	value, err := i.globals.Get(name)
	if err != nil {
		i.error(err)

		return nil
	}

	return value
}

func checkNumberOperands(operator Token, left, right any) error {
	_, okLeft := left.(float64)
	_, okRight := right.(float64)

	if okLeft && okRight {
		return nil
	}

	return NewLoxError(
		"interpreter",
		operator,
		"both operands must be numbers: %s and %s",
		stringify(left),
		stringify(right),
	)
}
