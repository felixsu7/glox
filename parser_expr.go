package main

import (
	"errors"
)

func (p *Parser) expression(parsingParams bool) (Expression, error) {
	expr, err := p.comma(parsingParams)
	if err != nil {
		return nil, err
	}

	if p.match(QUESTION_MARK) {
		middle, err := p.expression(parsingParams)
		if err != nil {
			return nil, err
		}

		if _, err := p.expect(COLON, "expected colon after middle expression"); err != nil {
			return nil, err
		}

		right, err := p.expression(parsingParams)
		if err != nil {
			return nil, err
		}

		return TernaryExpr{condition: expr, middle: middle, right: right}, nil
	}

	return expr, nil
}

func (p *Parser) comma(parsingParams bool) (Expression, error) {
	expr, err := p.assignment()
	if err != nil {
		return nil, err
	}

	if !parsingParams && p.match(COMMA) {
		right, err := p.comma(parsingParams)
		if err != nil {
			return nil, err
		}

		expr = BinaryExpr{
			operator: NewToken(COMMA, "", nil, p.previous().Line, p.previous().Column),
			left:     expr,
			right:    right,
		}

		return expr, nil
	}

	return expr, nil
}

func (p *Parser) assignment() (Expression, error) {
	expr, err := p.or()
	if err != nil {
		return nil, err
	}

	if p.match(EQUAL) {
		equals := p.previous()

		value, err := p.assignment()
		if err != nil {
			return nil, err
		}

		if varExpr, ok := expr.(VariableExpr); ok {
			name := varExpr.name

			return AssignExpr{name: name, value: value}, nil
		} else if get, ok := expr.(GetExpr); ok {
			return SetExpr{get.name, get.object, value}, nil
		}

		return nil, p.error(equals, "invalid assignment target")
	}

	return expr, err
}

func (p *Parser) or() (Expression, error) {
	expr, err := p.and()
	if err != nil {
		return nil, err
	}

	for p.match(OR) {
		operator := p.previous()

		right, err := p.and()
		if err != nil {
			return nil, err
		}

		expr = LogicalExpr{left: expr, operator: operator, right: right}
	}

	return expr, nil
}

func (p *Parser) and() (Expression, error) {
	expr, err := p.equality()
	if err != nil {
		return nil, err
	}

	for p.match(AND) {
		operator := p.previous()

		right, err := p.equality()
		if err != nil {
			return nil, err
		}

		expr = LogicalExpr{left: expr, operator: operator, right: right}
	}

	return expr, nil
}

func (p *Parser) equality() (Expression, error) {
	expr, err := p.comparison()
	if err != nil {
		return nil, err
	}

	for p.match(BANG_EQUAL, EQUAL_EQUAL) {
		operator := p.previous()

		right, err := p.comparison()
		if err != nil {
			return nil, err
		}

		expr = BinaryExpr{expr, operator, right}
	}

	return expr, nil
}

func (p *Parser) comparison() (Expression, error) {
	expr, err := p.term()
	if err != nil {
		return nil, err
	}

	for p.match(GREATER, GREATER_EQUAL, LESS, LESS_EQUAL) {
		operator := p.previous()

		right, err := p.term()
		if err != nil {
			return nil, err
		}

		expr = BinaryExpr{expr, operator, right}
	}

	return expr, nil
}

func (p *Parser) term() (Expression, error) {
	expr, err := p.factor()
	if err != nil {
		return nil, err
	}

	for p.match(MINUS, PLUS) {
		operator := p.previous()

		right, err := p.factor()
		if err != nil {
			return nil, err
		}

		expr = BinaryExpr{expr, operator, right}
	}

	return expr, nil
}

func (p *Parser) factor() (Expression, error) {
	expr, err := p.unary()
	if err != nil {
		return nil, err
	}

	for p.match(SLASH, STAR) {
		operator := p.previous()

		right, err := p.unary()
		if err != nil {
			return nil, err
		}

		expr = BinaryExpr{expr, operator, right}
	}

	return expr, err
}

func (p *Parser) unary() (Expression, error) {
	if p.match(BANG, MINUS) {
		operator := p.previous()
		right, err := p.unary()

		return UnaryExpr{operator, right}, err
	}

	if p.match(
		PLUS,
		STAR,
		SLASH,
		EQUAL_EQUAL,
		BANG_EQUAL,
		COMMA,
		LESS,
		LESS_EQUAL,
		GREATER,
		GREATER_EQUAL,
	) {
		_, err := p.unary()
		if err != nil {
			return nil, errors.Join(p.error(p.previous(), "binary operator without left operand"),
				err)
		}

		return nil, p.error(p.previous(), "binary operator without left operand")
	}

	return p.call()
}

func (p *Parser) call() (Expression, error) {
	expr, err := p.primary()
	if err != nil {
		return nil, err
	}

	for {
		if p.match(LEFT_PAREN) {
			expr, err = p.finishCall(expr)
			if err != nil {
				return nil, err
			}
		} else if p.match(DOT) {
			name, err := p.expect(IDENTIFIER, "expected identifier after dot")
			if err != nil {
				return nil, err
			}

			expr = GetExpr{expr, name}
		} else {
			break
		}
	}

	return expr, nil
}

func (p *Parser) finishCall(expr Expression) (Expression, error) {
	arguments := make([]Expression, 0)

	if !p.check(RIGHT_PAREN) {
		argument, err := p.expression(true)
		if err != nil {
			return nil, err
		}

		arguments = append(arguments, argument)

		for p.match(COMMA) {
			argument, err := p.expression(true)
			if err != nil {
				return nil, err
			}

			arguments = append(arguments, argument)
			if len(arguments) > 100 {
				return nil, p.error(p.previous(), "can not have more than 100 arguments")
			}
		}
	}

	paren, err := p.expect(RIGHT_PAREN, "expected right paren after arguments")
	if err != nil {
		return nil, err
	}

	return CallExpr{callee: expr, paren: paren, arguments: arguments}, nil
}

func (p *Parser) primary() (Expression, error) {
	if p.match(TRUE) {
		return LiteralExpr{true}, nil
	}

	if p.match(FALSE) {
		return LiteralExpr{false}, nil
	}

	if p.match(NIL) {
		return LiteralExpr{nil}, nil
	}

	if p.match(NUMBER, STRING) {
		return LiteralExpr{p.previous().Literal}, nil
	}

	if p.match(IDENTIFIER) {
		return VariableExpr{name: p.previous()}, nil
	}

	if p.match(LEFT_PAREN) {
		expr, err := p.expression(false)
		if err != nil {
			return nil, err
		}

		if _, err := p.expect(RIGHT_PAREN, "expected right paren after expression"); err != nil {
			return nil, err
		}

		return expr, nil
	}

	if p.check(FUN) {
		if p.lookahead().Type == LEFT_PAREN {
			_ = p.match(FUN)

			stmt, err := p.function("anonymous function")
			if err != nil {
				return nil, err
			}

			return LiteralExpr{value: LoxFunction{declaration: stmt.(FunctionStmt)}}, nil
		} else {
			return nil, p.error(p.previous(), "expected left paren after function definition")
		}
	}

	return nil, p.error(p.previous(), "expected expression")
}
