package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type RuntimeOptions struct {
	echoExpr             bool
	forgiveNoSemicolons  bool
	checkUnusedVariables bool
}

type Lox struct {
	HadError       bool
	interpreter    Interpreter
	runtimeOptions RuntimeOptions
}

func NewLox() Lox {
	l := Lox{
		interpreter: NewInterpreter(),
	}

	return l
}

func (l *Lox) Run(source string, runtimeOptions RuntimeOptions) error {
	l.interpreter.echoExpr = runtimeOptions.echoExpr

	s := NewScanner(source)

	tokens, errs := s.Scan()
	if len(errs) != 0 {
		l.HadError = true

		return errors.Join(errs...)
	}

	p := NewParser(tokens, runtimeOptions.forgiveNoSemicolons)

	program, errs := p.Parse()
	if len(errs) != 0 {
		l.HadError = true

		return errors.Join(errs...)
	}

	resolver := Resolver{
		interpreter: &l.interpreter,
		scopes:      NewStack[map[string]bool](),
	}

	resolver.resolveMany(program.statements)

	if resolver.latestError != nil {
		l.HadError = true

		return resolver.latestError
	}

	if runtimeOptions.checkUnusedVariables {
		unused := resolver.CheckUnusedVariables()
		if len(unused) != 0 {
			errs := make([]error, 0)
			for _, variable := range unused {
				errs = append(
					errs,
					NewLoxError(
						"warning/resolver",
						variable,
						"unused variable: %q",
						variable.Lexeme,
					),
				)
			}

			fmt.Println(errors.Join(errs...))
		}
	}

	errs = l.interpreter.Interpret(program)
	if len(errs) != 0 {
		l.HadError = true

		return errors.Join(errs...)
	}

	return nil
}

func (l *Lox) RunFile(path string) error {
	l.runtimeOptions = RuntimeOptions{
		checkUnusedVariables: true,
	}

	file, err := os.Open(path) //nolint:gosec
	if err != nil {
		return err
	}

	source, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	if err := l.Run(string(source), l.runtimeOptions); err != nil {
		return err
	}

	return nil
}

func (l *Lox) RunREPL() error {
	l.runtimeOptions = RuntimeOptions{
		echoExpr: true, forgiveNoSemicolons: true,
	}
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("glox REPL")

Repl:
	for {
		fmt.Print("> ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return err
		}

		input = strings.TrimSuffix(input, "\n")

		if strings.HasPrefix(input, "@") {
			args := strings.Split(input[1:len(input)-1], " ")
			switch args[0] {
			case "exit":
				break Repl
			case "forgiveNoSemicolons":
				l.runtimeOptions.forgiveNoSemicolons = !l.runtimeOptions.forgiveNoSemicolons
				fmt.Printf("set to %t\n", l.runtimeOptions.forgiveNoSemicolons)
			case "echoExpr":
				l.runtimeOptions.echoExpr = !l.runtimeOptions.echoExpr
				fmt.Printf("set to %t\n", l.runtimeOptions.echoExpr)
			case "runFile":
				if len(args) <= 1 {
					fmt.Println("runs the given paths separated by space as lox source files.")

					break
				}
				for _, path := range args[1:] {
					if err := l.RunFile(path); err != nil {
						fmt.Println(path+": ", err)

						l.HadError = false
						l.interpreter.hadError = false
						l.interpreter.errorStack = make([]error, 0)

					}
				}
			default:
				fmt.Println("unknown repl command:", args[0])
			}

			continue
		}

		if err := l.Run(input, l.runtimeOptions); err != nil {
			fmt.Println(err)

			l.HadError = false
			l.interpreter.hadError = false
			l.interpreter.errorStack = make([]error, 0)
		}
	}

	return nil
}

/*

func (l *Lox) error(line int, message string) {
	l.report(line, "", message)
}

func (l *Lox) report(line int, where, message string) {
	fmt.Printf("[line %d] Error %s: %q", line, where, message)

	l.HadError = true
}
*/
