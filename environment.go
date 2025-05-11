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

func (e *Environment) Define(name string, value any) {
	e.variables[name] = value
}

func (e *Environment) Assign(name Token, value any) error {
	if _, exists := e.variables[name.Lexeme]; exists {
		e.variables[name.Lexeme] = value

		return nil
	}

	if e.enclosing != nil {
		if err := e.enclosing.Assign(name, value); err != nil {
			return err
		}

		return nil
	}

	return NewLoxError("interpreter/environment", name, "undefined variable: %q", name.Lexeme)
}

func (e *Environment) Get(name Token) (any, error) {
	if value, exists := e.variables[name.Lexeme]; exists {
		return value, nil
	}

	if e.enclosing != nil {
		return e.enclosing.Get(name)
	}

	return nil, NewLoxError("interpreter/environment", name, "undefined variable: %q", name.Lexeme)
}

func (e *Environment) Exists(name Token) bool {
	if _, exists := e.variables[name.Lexeme]; exists {
		return true
	}

	return false
}

func (e *Environment) GetAt(distance int, name string) any {
	return e.ancestor(distance).variables[name]
}

func (e *Environment) AssignAt(distance int, name Token, value any) {
	e.ancestor(distance).variables[name.Lexeme] = value
}

func (e *Environment) ancestor(distance int) *Environment {
	env := e
	for range distance {
		env = env.enclosing
	}

	return env
}
