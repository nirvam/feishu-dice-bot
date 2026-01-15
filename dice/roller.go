package dice

import (
	"fmt"
)

// Roll parses and evaluates a dice expression string.
// It returns the total result, a string representation of the parsed expression,
// the collected statistics of the roll, and an error if the expression is invalid.
func Roll(expression string) (total int, details string, stats Statistics, err error) {
	// The parser uses panic for error handling. We recover here to turn panics
	// into a regular error return.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid dice expression: %v", r)
			// Return zero stats on error
			stats = Statistics{}
		}
	}()

	// 1. Lexer: Tokenize the input string
	l := NewLexer(expression)

	// 2. Parser: Build the Abstract Syntax Tree (AST)
	p := NewParser(l)
	ast := p.Parse()

	// 3. Evaluator: Calculate the final result from the AST
	// and get the runtime details (actual rolls)
	total, details, stats = ast.Eval()

	// If we reached here without a panic, err is nil
	return total, details, stats, nil
}
