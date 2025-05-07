package main

import (
	"fmt"
	"slices"
)

type Parser struct {
	tokens              []Token
	current             int
	forgiveNoSemicolons bool
}

func NewParser(tokens []Token, forgiveNoSemicolons bool) Parser {
	p := Parser{
		tokens:              tokens,
		forgiveNoSemicolons: forgiveNoSemicolons,
	}

	return p
}

func (p *Parser) Parse() (Program, []error) {
	statements := make([]Statement, 0)
	errors := make([]error, 0)

	for !p.isAtEnd() {
		statement, err := p.declaration()
		if err != nil {
			errors = append(errors, err)

			p.synchronize()
		}

		statements = append(statements, statement)
	}

	return Program{statements: statements}, errors
}

func (p *Parser) error(token Token, message string) error {
	text := fmt.Sprintf("%q: %q", token, message)

	return LoxError{
		Line:    token.Line,
		Message: text,
	}
}

func (p *Parser) synchronize() {
	p.advance()

	for !p.isAtEnd() {
		if p.previous().Type == SEMICOLON {
			return
		}

		if isOneOfThem(p.peek().Type, CLASS, FUN, VAR, FOR, IF, WHILE, RETURN, PRINT) {
			return
		}

		p.advance()
	}
}

func (p *Parser) expect(tokenType TokenType, message string) (Token, error) {
	if p.check(tokenType) {
		return p.advance(), nil
	}

	return Token{}, p.error(p.peek(), message)
}

func (p *Parser) match(tokenTypes ...TokenType) bool {
	return slices.ContainsFunc(tokenTypes, func(t TokenType) bool {
		if p.check(t) {
			p.advance()

			return true
		}

		return false
	})
}

func (p *Parser) check(tokenType TokenType) bool {
	if p.isAtEnd() {
		return false
	}

	return p.peek().Type == tokenType
}

func (p *Parser) peek() Token {
	return p.tokens[p.current]
}

func (p *Parser) previous() Token {
	if p.current <= 0 {
		return NewToken(EOF, "", nil, -1)
	}

	return p.tokens[p.current-1]
}

func (p *Parser) advance() Token {
	if !p.isAtEnd() {
		p.current++
	}

	return p.previous()
}

func (p *Parser) lookahead() Token {
	if p.current+1 >= len(p.tokens) {
		return NewToken(EOF, "", nil, -1)
	}

	return p.tokens[p.current+1]
}

func (p *Parser) isAtEnd() bool {
	return p.peek().Type == EOF
}
