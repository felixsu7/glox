package main

type LoxClass struct {
	name Token
}

func (c LoxClass) String() string {
	return "<class " + c.name.Lexeme + ">"
}

func (c LoxClass) Call(i *Interpreter, arguments []any) any {
	return LoxInstance{class: &c, fields: make(map[string]any)}
}

func (c LoxClass) Arity() int {
	return 0
}

type LoxInstance struct {
	class  *LoxClass
	fields map[string]any
}

func (i LoxInstance) String() string {
	return "<" + i.class.name.Lexeme + " instance>"
}

func (i LoxInstance) Get(interpreter *Interpreter, name Token) any {
	if value, exists := i.fields[name.Lexeme]; exists {
		return value
	}

	interpreter.reportError(name, "undefined property")

	return nil
}

func (i LoxInstance) Set(interpreter *Interpreter, name Token, value any) {
	i.fields[name.Lexeme] = value
}
