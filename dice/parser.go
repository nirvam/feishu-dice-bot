package dice

import (
	"fmt"
	"strconv"
)

type Parser struct {
	lexer     *Lexer
	curToken  Token
	peekToken Token
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{lexer: l}
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

func (p *Parser) curTokenIs(t TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) Parse() Expr {
	return p.parseExpression()
}

// Level 1: Addition and Subtraction (Lowest Priority)
// Expression -> Term { (+|-) Term }
func (p *Parser) parseExpression() Expr {
	left := p.parseTerm()

	for p.curTokenIs(TOKEN_PLUS) || p.curTokenIs(TOKEN_MINUS) {
		op := p.curToken.Value
		p.nextToken()
		right := p.parseTerm()
		left = &BinaryExpr{Left: left, Right: right, Op: op}
	}
	return left
}

// Level 2: Multiplication (Medium Priority)
// Term -> Factor { (*) Factor }
func (p *Parser) parseTerm() Expr {
	left := p.parseFactor()

	for p.curTokenIs(TOKEN_MUL) {
		op := p.curToken.Value
		p.nextToken()
		right := p.parseFactor()
		left = &BinaryExpr{Left: left, Right: right, Op: op}
	}
	return left
}

// Level 3: Factor (High Priority: Parentheses, Dice, Numbers)
// Factor -> ( Expression ) | DiceExpression | Integer
func (p *Parser) parseFactor() Expr {
	if p.curTokenIs(TOKEN_LPAREN) {
		p.nextToken()
		exp := p.parseExpression()
		if !p.curTokenIs(TOKEN_RPAREN) {
			panic("expected closing parenthesis")
		}
		p.nextToken()
		return exp
	}

	// Try parsing as Dice command or Integer
	// Dice commands can be "3d20" or "d6" (implied 1)

	var count int
	isDice := false

	if p.curTokenIs(TOKEN_INT) {
		val, err := strconv.Atoi(p.curToken.Value)
		if err != nil {
			panic(fmt.Sprintf("invalid integer value: %s", p.curToken.Value))
		}
		p.nextToken()

		// If next is 'd', this number is the dice count
		if p.curTokenIs(TOKEN_D) {
			count = val
			isDice = true
			p.nextToken()
		} else {
			return &IntegerLiteral{Value: val}
		}
	} else if p.curTokenIs(TOKEN_D) {
		// Starts with 'd', e.g., "d6", default to 1d6
		count = 1
		isDice = true
		p.nextToken()
	}

	if isDice {
		// Must follow with sides (INT) or Fudge identifier (F)
		var sides int
		isFudge := false

		if p.curTokenIs(TOKEN_F) {
			isFudge = true
			p.nextToken()
		} else if p.curTokenIs(TOKEN_INT) {
			var err error
			sides, err = strconv.Atoi(p.curToken.Value)
			if err != nil {
				panic(fmt.Sprintf("invalid dice sides value: %s", p.curToken.Value))
			}
			p.nextToken()
		} else {
			panic("expected dice sides or 'F' after 'd'")
		}

		// Check modifiers (^ or v) and optional count
		keep := "all"
		keepCount := 1

		if p.curTokenIs(TOKEN_HIGH) {
			keep = "high"
			p.nextToken()
			if p.curTokenIs(TOKEN_INT) {
				val, err := strconv.Atoi(p.curToken.Value)
				if err == nil {
					keepCount = val
					p.nextToken()
				}
			}
		} else if p.curTokenIs(TOKEN_LOW) {
			keep = "low"
			p.nextToken()
			if p.curTokenIs(TOKEN_INT) {
				val, err := strconv.Atoi(p.curToken.Value)
				if err == nil {
					keepCount = val
					p.nextToken()
				}
			}
		}

		return &DiceExpr{Count: count, Sides: sides, IsFudge: isFudge, Keep: keep, KeepCount: keepCount}
	}

	panic(fmt.Sprintf("unexpected token: %s", p.curToken.Value))
}
