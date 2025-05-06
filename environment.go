package main

type Environment struct {
	variables map[string]any
	enclosing *Environment
}

func NewEnvironment() Environment {
	return Environment{
		variables: make(map[string]any),
	}
}

func NewEnvironmentWithEnclosing(enclosing Environment) Environment {
	return Environment{
		variables: make(map[string]any),
		enclosing: &enclosing,
	}
}

func (e *Environment) define(name string, value any) {
	e.variables[name] = value
}

func (e *Environment) assign(name Token, value any) error {
	if _, exists := e.variables[name.Lexeme]; exists {
		e.variables[name.Lexeme] = value

		return nil
	}

	if e.enclosing != nil {
		if err := e.enclosing.assign(name, value); err != nil {
			return err
		}

		return nil
	}

	return NewLoxError(name.Line, "undefined variable: %q", name.Lexeme)
}

func (e *Environment) get(name Token) (any, error) {
	if value, exists := e.variables[name.Lexeme]; exists {
		return value, nil
	}

	if e.enclosing != nil {
		return e.enclosing.get(name)
	}

	return nil, NewLoxError(name.Line, "undefined variable: %q", name.Lexeme)
}

func (e *Environment) exists(name Token) bool {
	if _, exists := e.variables[name.Lexeme]; exists {
		return true
	}

	return false
}
