package main

import "fmt"

type LoxCallable interface {
	Call(*Interpreter, []any) any
	Arity() int
	fmt.Stringer
}

type LoxFunction struct {
	declaration FunctionStmt
	closure     Environment
}

func (f LoxFunction) Call(i *Interpreter, args []any) any {
	environment := NewEnvironmentWithEnclosing(f.closure)
	for idx := range f.declaration.parameters {
		environment.define(f.declaration.parameters[idx].Lexeme, args[idx])
	}

	return i.executeBlock(f.declaration.body, environment)
}

func (f LoxFunction) Arity() int {
	return len(f.declaration.parameters)
}

func (f LoxFunction) String() string {
	if f.declaration.name.Lexeme != "" {
		return fmt.Sprintf("<function %s>", f.declaration.name.Lexeme)
	}

	return "<anonymous function>"
}

type NativeFunction struct {
	name  string
	arity int
	body  func(*Interpreter, []any) any
}

func NewNativeFunction(name string, arity int, body func(*Interpreter, []any) any) NativeFunction {
	return NativeFunction{
		name:  name,
		arity: arity,
		body:  body,
	}
}

func (f NativeFunction) Call(i *Interpreter, arguments []any) any {
	return f.body(i, arguments)
}

func (f NativeFunction) Arity() int {
	return f.arity
}

func (f NativeFunction) String() string {
	return fmt.Sprintf("<native function %s>", f.name)
}
