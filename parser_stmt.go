package main

func (p *Parser) declaration() (Statement, error) {
	if p.match(VAR) {
		stmt, err := p.varDeclaration()
		if err != nil {
			return nil, err
		}

		return stmt, nil
	}

	if p.check(FUN) && p.lookahead().Type != LEFT_PAREN {
		_ = p.match(FUN)

		if p.check(IDENTIFIER) {
			stmt, err := p.function("function")
			if err != nil {
				return nil, err
			}

			return stmt, nil
		} else {
			return nil, p.error(p.previous(), "expected identifier after fun statement")
		}
	}

	if p.match(CLASS) {
		stmt, err := p.classDeclaration()
		if err != nil {
			return nil, err
		}

		return stmt, nil
	}

	stmt, err := p.statement()
	if err != nil {
		return nil, err
	}

	return stmt, nil
}

func (p *Parser) varDeclaration() (Statement, error) {
	name, err := p.expect(IDENTIFIER, "expected identifier after var")
	if err != nil {
		return nil, err
	}

	var initializer Expression
	if p.match(EQUAL) {
		initializer, err = p.expression(false)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(SEMICOLON, "expected semicolon after variable declaration"); err != nil &&
		!p.forgiveNoSemicolons {
		return nil, err
	}

	return VarStmt{name: name, initializer: initializer}, nil
}

func (p *Parser) function(kind string) (Statement, error) {
	var name Token

	if p.check(IDENTIFIER) {
		name = p.advance()
	}

	if _, err := p.expect(LEFT_PAREN, "expected left paren after "+kind+" identifier"); err != nil {
		return nil, err
	}

	parameters := make([]Token, 0)

	if !p.check(RIGHT_PAREN) {
		param, err := p.expect(IDENTIFIER, "expected parameter name(s) or right paren")
		if err != nil {
			return nil, err
		}

		parameters = append(parameters, param)

		for p.match(COMMA) {
			param, err := p.expect(IDENTIFIER, "expected parameter name(s) or right paren")
			if err != nil {
				return nil, err
			}

			parameters = append(parameters, param)

			if len(parameters) > 100 {
				return nil, p.error(param, "can not have more than 100 parameters")
			}
		}
	}

	if _, err := p.expect(RIGHT_PAREN, "expected right paren after "+kind+" parameters"); err != nil {
		return nil, err
	}

	if _, err := p.expect(LEFT_BRACE, "expected left brace after "+kind+" signature"); err != nil {
		return nil, err
	}

	body, err := p.block()
	if err != nil {
		return nil, err
	}

	return FunctionStmt{name: name, parameters: parameters, body: body}, nil
}

func (p *Parser) classDeclaration() (Statement, error) {
	name, err := p.expect(IDENTIFIER, "expected identifier after class keyword")
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(LEFT_BRACE, "expected left brace after identifier"); err != nil {
		return nil, err
	}

	methods := make([]FunctionStmt, 0)

	for !p.check(RIGHT_BRACE) && p.isAtEnd() {
		fn, err := p.function("method")
		if err != nil {
			return nil, err
		}

		methods = append(methods, fn.(FunctionStmt))
	}

	if _, err := p.expect(RIGHT_BRACE, "expected right brace after class declaration"); err != nil {
		return nil, err
	}

	return ClassStmt{name: name, methods: methods}, nil
}

func (p *Parser) statement() (Statement, error) {
	if p.match(IF) {
		return p.ifStmt()
	}

	if p.match(WHILE) {
		return p.whileStmt()
	}

	if p.match(BREAK) {
		return p.breakStmt()
	}

	if p.match(FOR) {
		return p.forStmt()
	}

	if p.match(RETURN) {
		return p.returnStmt()
	}

	if p.match(PRINT) {
		return p.printStmt()
	}

	if p.match(LEFT_BRACE) {
		statements, err := p.block()
		if err != nil {
			return nil, err
		}

		return BlockStmt{statements: statements}, nil
	}

	return p.expressionStmt()
}

func (p *Parser) block() ([]Statement, error) {
	statements := make([]Statement, 0)

	for !p.check(RIGHT_BRACE) && !p.isAtEnd() {
		stmt, err := p.declaration()
		if err != nil {
			return nil, err
		}

		statements = append(statements, stmt)
	}

	if _, err := p.expect(RIGHT_BRACE, "expected right brace after block end"); err != nil {
		return nil, err
	}

	return statements, nil
}

func (p *Parser) printStmt() (Statement, error) {
	value, err := p.expression(false)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(SEMICOLON, "expected semicolon after expression"); err != nil &&
		!p.forgiveNoSemicolons {
		return nil, err
	}

	return PrintStmt{expression: value}, nil
}

func (p *Parser) expressionStmt() (Statement, error) {
	expr, err := p.expression(false)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(SEMICOLON, "expected semicolon after expression"); err != nil &&
		!p.forgiveNoSemicolons {
		return nil, err
	}

	return ExpressionStmt{expression: expr}, nil
}

func (p *Parser) ifStmt() (Statement, error) {
	if _, err := p.expect(LEFT_PAREN, "expected left paren after if"); err != nil {
		return nil, err
	}

	condition, err := p.expression(false)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(RIGHT_PAREN, "expected right paren after expression"); err != nil {
		return nil, err
	}

	thenBranch, err := p.statement()
	if err != nil {
		return nil, err
	}

	var elseBranch Statement
	if p.match(ELSE) {
		elseBranch, err = p.statement()
		if err != nil {
			return nil, err
		}
	}

	return IfStmt{condition: condition, thenBranch: thenBranch, elseBranch: elseBranch}, nil
}

func (p *Parser) whileStmt() (Statement, error) {
	if _, err := p.expect(LEFT_PAREN, "expected left paren after while"); err != nil {
		return nil, err
	}

	condition, err := p.expression(false)
	if err != nil {
		return nil, err
	}

	if _, err := p.expect(RIGHT_PAREN, "expected right paren after expression"); err != nil {
		return nil, err
	}

	body, err := p.statement()
	if err != nil {
		return nil, err
	}

	return WhileStmt{condition: condition, body: body}, nil
}

func (p *Parser) forStmt() (Statement, error) {
	if _, err := p.expect(LEFT_PAREN, "expected left paren after for"); err != nil {
		return nil, err
	}

	var err error

	var initializer Statement

	switch {
	case p.match(SEMICOLON):
		initializer = nil
	case p.match(VAR):
		initializer, err = p.varDeclaration()
		if err != nil {
			return nil, err
		}
	default:
		initializer, err = p.expressionStmt()
		if err != nil {
			return nil, err
		}
	}

	var condition Expression
	if !p.check(SEMICOLON) {
		condition, err = p.expression(false)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(SEMICOLON, "expected semicolon after for loop condition"); err != nil {
		return nil, err
	}

	var increment Expression
	if !p.check(RIGHT_PAREN) {
		increment, err = p.expression(false)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(RIGHT_PAREN, "expected right paren after for"); err != nil {
		return nil, err
	}

	body, err := p.statement()
	if err != nil {
		return nil, err
	}

	if increment != nil {
		body = BlockStmt{statements: []Statement{body, ExpressionStmt{expression: increment}}}
	}

	if condition == nil {
		condition = LiteralExpr{value: true}
	}

	body = WhileStmt{condition: condition, body: body}

	if initializer != nil {
		body = BlockStmt{statements: []Statement{initializer, body}}
	}

	return body, nil
}

func (p *Parser) breakStmt() (Statement, error) {
	if _, err := p.expect(SEMICOLON, "expected semicolon after break statement"); err != nil &&
		!p.forgiveNoSemicolons {
		return nil, err
	}

	return BreakStmt{}, nil
}

func (p *Parser) returnStmt() (Statement, error) {
	keyword := p.previous()

	var value Expression

	if !p.check(SEMICOLON) {
		var err error

		value, err = p.expression(false)
		if err != nil {
			return nil, err
		}
	}

	if _, err := p.expect(SEMICOLON, "expected semicolon after return value"); err != nil &&
		!p.forgiveNoSemicolons {
		return nil, err
	}

	return ReturnStmt{keyword: keyword, value: value}, nil
}
