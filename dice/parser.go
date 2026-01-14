package dice

import (
	"fmt"
	"strconv"
)

// ==========================================
// 3. Parser (语法分析 - 递归下降)
// ==========================================

type Parser struct {
	lexer     *Lexer
	curToken  Token
	peekToken Token
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{lexer: l}
	p.nextToken() // 初始化 cur
	p.nextToken() // 初始化 peek
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.lexer.NextToken()
}

// Check if current token matches expected type
func (p *Parser) curTokenIs(t TokenType) bool {
	return p.curToken.Type == t
}

// 这里的 Parse 是入口
func (p *Parser) Parse() Expr {
	return p.parseExpression()
}

// Level 1: 加法和减法 (优先级最低)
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

// Level 2: 乘法 (优先级中)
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

// Level 3: 因子 (优先级高：括号、掷骰、数字)
// Factor -> ( Expression ) | DiceExpression | Integer
func (p *Parser) parseFactor() Expr {
	// 1. 处理括号
	if p.curTokenIs(TOKEN_LPAREN) {
		p.nextToken()
		exp := p.parseExpression()
		if !p.curTokenIs(TOKEN_RPAREN) {
			panic("expected closing parenthesis")
		}
		p.nextToken()
		return exp
	}

	// 2. 尝试解析为掷骰命令 (Dice) 或者 数字
	// 掷骰命令可能是 "3d20" 或者 "d6" (隐含1)

	var count int
	isDice := false

	if p.curTokenIs(TOKEN_INT) {
		val, err := strconv.Atoi(p.curToken.Value)
		if err != nil {
			panic(fmt.Sprintf("invalid integer value: %s", p.curToken.Value))
		}
		p.nextToken()

		// 如果下一个是 'd'，说明这个数字是骰子数量
		if p.curTokenIs(TOKEN_D) {
			count = val
			isDice = true
			p.nextToken() // 消耗 'd'
		} else {
			// 如果不是 'd'，它只是一个普通数字
			return &IntegerLiteral{Value: val}
		}
	} else if p.curTokenIs(TOKEN_D) {
		// 以 'd' 开头，例如 "d6"，默认为 1d6
		count = 1
		isDice = true
		p.nextToken() // 消耗 'd'
	}

	if isDice {
		// 此时必须紧跟面数 (INT) 或者 Fudge 标识 (F)
		var sides int
		isFudge := false

		if p.curTokenIs(TOKEN_F) {
			isFudge = true
			p.nextToken() // 消耗 'F'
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

		// 检查后缀修饰符 (^ 或 v) 和可选的数量
		keep := "all"
		keepCount := 1

		if p.curTokenIs(TOKEN_HIGH) {
			keep = "high"
			p.nextToken()
			// Optional Keep Count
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
			// Optional Keep Count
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