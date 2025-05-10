package main

import (
	"fmt"
	"math/rand"
)

type TokenType int

const (
	LEFT_PAREN TokenType = iota
	RIGHT_PAREN
	LEFT_BRACE
	RIGHT_BRACE
	COMMA
	DOT
	MINUS
	PLUS
	SEMICOLON
	COLON
	QUESTION_MARK
	SLASH
	STAR

	BANG
	BANG_EQUAL
	EQUAL
	EQUAL_EQUAL
	GREATER
	GREATER_EQUAL
	LESS
	LESS_EQUAL

	IDENTIFIER
	STRING
	NUMBER

	AND
	BREAK
	CLASS
	ELSE
	FALSE
	FUN
	FOR
	IF
	NIL
	OR
	PRINT
	RETURN
	SUPER
	THIS
	TRUE
	VAR
	WHILE

	EOF
)

var stringedTypes = []string{
	"LEFT_PAREN",
	"RIGHT_PAREN",
	"LEFT_BRACE",
	"RIGHT_BRACE",
	"COMMA",
	"DOT",
	"MINUS",
	"PLUS",
	"SEMICOLON",
	"COLON",
	"QUESTION_MARK",
	"SLASH",
	"STAR",
	"BANG",
	"BANG_EQUAL",
	"EQUAL",
	"EQUAL_EQUAL",
	"GREATER",
	"GREATER_EQUAL",
	"LESS",
	"LESS_EQUAL",
	"IDENTIFIER",
	"STRING",
	"NUMBER",
	"AND",
	"BREAK",
	"CLASS",
	"ELSE",
	"FALSE",
	"FUN",
	"FOR",
	"IF",
	"NIL",
	"OR",
	"PRINT",
	"RETURN",
	"SUPER",
	"THIS",
	"TRUE",
	"VAR",
	"WHILE",
	"EOF",
}

type Token struct {
	Type    TokenType
	Lexeme  string
	Literal any
	Line    int
	Column  int
	random  int
}

func (t TokenType) String() string {
	return stringedTypes[t]
}

func NewToken(tokenType TokenType, lexeme string, literal any, line int) Token {
	return Token{
		Type:    tokenType,
		Lexeme:  lexeme,
		Literal: literal,
		Line:    line,
		// The workaround to broken behavior on for loops.
		// This makes the Interpreter.locals keys "un-collide" as the keys are interfaces (Expressions).
		// Maybe Java, the book's language, does something different than Go when it comes to interfaces/objects as map keys.
		// ./testfiles/forloopfixing_while.lox is perfectly fine without this while ./testfiles/forloopfixing.lox does not.
		// The differences of these files are that in the while loop version, the statements are in different lines and thus result in different enough keys, the for loop version stuffs 3 expressions/statements in one line, resulting in one map entry incorrectly overridden.
		// Using the Column field would be much better here, but i am lazy.

		random: rand.Int(),
		//	Column:  column,
	}
}

func (t Token) String() string {
	return fmt.Sprintf("%s %s %#v", t.Type, t.Lexeme, t.Literal)
}
