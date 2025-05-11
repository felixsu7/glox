package main

import (
	"fmt"
	"strconv"
)

type Scanner struct {
	source   []rune
	start    int
	current  int
	line     int
	column   int
	tokens   []Token
	keywords map[string]TokenType
}

func NewScanner(source string) Scanner {
	s := Scanner{
		source:   []rune(source),
		line:     1,
		column:   1,
		tokens:   make([]Token, 0),
		keywords: make(map[string]TokenType),
	}

	s.setupKeywords()

	return s
}

func (s *Scanner) setupKeywords() {
	s.keywords["and"] = AND
	s.keywords["break"] = BREAK
	s.keywords["class"] = CLASS
	s.keywords["else"] = ELSE
	s.keywords["false"] = FALSE
	s.keywords["for"] = FOR
	s.keywords["fun"] = FUN
	s.keywords["if"] = IF
	s.keywords["nil"] = NIL
	s.keywords["or"] = OR
	s.keywords["print"] = PRINT
	s.keywords["return"] = RETURN
	s.keywords["super"] = SUPER
	s.keywords["this"] = THIS
	s.keywords["true"] = TRUE
	s.keywords["var"] = VAR
	s.keywords["while"] = WHILE
}

func (s *Scanner) Scan() ([]Token, []error) {
	errors := make([]error, 0)

	for !s.IsAtEnd() {
		s.start = s.current
		if err := s.scanToken(); err != nil {
			errors = append(errors, err)
		}
	}

	s.tokens = append(s.tokens, NewToken(EOF, "", nil, s.line, s.column))

	return s.tokens, errors
}

func (s *Scanner) scanToken() error {
	c := s.consume()
	switch c {
	case '(':
		s.addToken(LEFT_PAREN, nil)
	case ')':
		s.addToken(RIGHT_PAREN, nil)
	case '{':
		s.addToken(LEFT_BRACE, nil)
	case '}':
		s.addToken(RIGHT_BRACE, nil)
	case ',':
		s.addToken(COMMA, nil)
	case '.':
		s.addToken(DOT, nil)
	case '-':
		s.addToken(MINUS, nil)
	case '+':
		s.addToken(PLUS, nil)
	case ';':
		s.addToken(SEMICOLON, nil)
	case ':':
		s.addToken(COLON, nil)
	case '?':
		s.addToken(QUESTION_MARK, nil)
	case '*':
		s.addToken(STAR, nil)
	case '!':
		if s.expect('=') {
			s.addToken(BANG_EQUAL, nil)
		} else {
			s.addToken(BANG, nil)
		}
	case '=':
		if s.expect('=') {
			s.addToken(EQUAL_EQUAL, nil)
		} else {
			s.addToken(EQUAL, nil)
		}
	case '<':
		if s.expect('=') {
			s.addToken(LESS_EQUAL, nil)
		} else {
			s.addToken(LESS, nil)
		}
	case '>':
		if s.expect('=') {
			s.addToken(GREATER_EQUAL, nil)
		} else {
			s.addToken(GREATER, nil)
		}
	case '/':
		if s.expect('/') {
			for s.peek() != '\n' && !s.IsAtEnd() {
				s.consume()
			}

			break
		}

		if s.expect('*') {
			for !s.IsAtEnd() {
				if s.consume() == '*' && s.expect('/') {
					break
				}
			}

			break
		}

		s.addToken(SLASH, nil)

	case '"':
		if err := s.parseString(); err != nil {
			return err
		}
	case ' ':
	case '\r':
	case '\t':
		break
	case '\n':
		s.line++
		s.column = 1
	default:
		if isDigit(c) {
			if err := s.parseNumber(); err != nil {
				return err
			}

			break
		}

		if isAlpha(c) {
			if err := s.parseIdentifier(); err != nil {
				return err
			}

			break
		}

		return s.reportError("unexpected character: %q", c)
	}

	return nil
}

func (s *Scanner) parseIdentifier() error {
	for isAlphanumeric(s.peek()) {
		s.consume()
	}

	text := string(s.source[s.start:s.current])

	tokenType, exists := s.keywords[text]
	if !exists {
		tokenType = IDENTIFIER
	}

	s.addToken(tokenType, nil)

	return nil
}

func (s *Scanner) parseNumber() error {
	for isDigit(s.peek()) {
		s.consume()
	}

	if s.peek() == '.' && isDigit(s.peekNext()) {
		s.consume()

		for isDigit(s.peek()) {
			s.consume()
		}
	}

	value, err := strconv.ParseFloat(string(s.source[s.start:s.current]), 64)
	if err != nil {
		return err
	}

	s.addToken(NUMBER, value)

	return nil
}

func (s *Scanner) parseString() error {
	for s.peek() != '"' && !s.IsAtEnd() {
		if s.peek() == '\n' {
			s.line++
			s.column = 1
		}

		s.consume()
	}

	if s.IsAtEnd() {
		return s.reportError("unterminated string")
	}

	s.consume()

	value := string(s.source[s.start+1 : s.current-1])
	s.addToken(STRING, value)

	return nil
}

func (s *Scanner) expect(expected rune) bool {
	if s.IsAtEnd() {
		return false
	}

	if s.source[s.current] != expected {
		return false
	}

	s.current++

	return true
}

func (s *Scanner) peek() rune {
	if s.IsAtEnd() {
		return 0
	}

	return s.source[s.current]
}

func (s *Scanner) peekNext() rune {
	if s.current+1 >= len(s.source) {
		return 0
	}

	return s.source[s.current+1]
}

func (s *Scanner) consume() rune {
	s.current++
	s.column++

	return s.source[s.current-1]
}

func (s *Scanner) addToken(tokenType TokenType, literal any) {
	text := string(s.source[s.start:s.current])
	s.tokens = append(s.tokens, NewToken(tokenType, text, literal, s.line, s.column-1))
}

func (s *Scanner) IsAtEnd() bool {
	return s.current >= len(s.source)
}

func (s *Scanner) reportError(message string, data ...any) error {
	return LoxError{
		Where:   "scanner",
		Message: fmt.Sprintf(message, data...),
		Line:    s.line,
		Column:  s.column,
	}
}
