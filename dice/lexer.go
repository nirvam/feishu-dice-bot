package dice

import (
	"unicode"
)

type TokenType int

const (
	TOKEN_EOF TokenType = iota
	TOKEN_INT
	TOKEN_D
	TOKEN_PLUS
	TOKEN_MINUS
	TOKEN_MUL
	TOKEN_LPAREN
	TOKEN_RPAREN
	TOKEN_HIGH
	TOKEN_LOW
	TOKEN_F
)

type Token struct {
	Type  TokenType
	Value string
}

type Lexer struct {
	input string
	pos   int
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input, pos: 0}
}

func (l *Lexer) NextToken() Token {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.input[l.pos])) {
		l.pos++
	}

	if l.pos >= len(l.input) {
		return Token{Type: TOKEN_EOF}
	}

	ch := l.input[l.pos]

	if unicode.IsDigit(rune(ch)) {
		start := l.pos
		for l.pos < len(l.input) && unicode.IsDigit(rune(l.input[l.pos])) {
			l.pos++
		}
		return Token{Type: TOKEN_INT, Value: l.input[start:l.pos]}
	}

	l.pos++
	switch ch {
	case 'd', 'D':
		return Token{Type: TOKEN_D, Value: "d"}
	case 'f', 'F':
		return Token{Type: TOKEN_F, Value: "F"}
	case '+':
		return Token{Type: TOKEN_PLUS, Value: "+"}
	case '-':
		return Token{Type: TOKEN_MINUS, Value: "-"}
	case '*':
		return Token{Type: TOKEN_MUL, Value: "*"}
	case '(':
		return Token{Type: TOKEN_LPAREN, Value: "("}
	case ')':
		return Token{Type: TOKEN_RPAREN, Value: ")"}
	case '^':
		return Token{Type: TOKEN_HIGH, Value: "^"}
	case 'v':
		return Token{Type: TOKEN_LOW, Value: "v"}
	}

	return Token{Type: TOKEN_EOF}
}
