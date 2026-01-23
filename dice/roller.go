package dice

import (
	"fmt"
)

// Roll parses and evaluates a dice expression string.
// It returns the total result, a string representation of the parsed expression,
// the collected statistics of the roll, and an error if the expression is invalid.
//
// Deprecated: Use ParticipleRoll instead. This function is retained for backward
// compatibility but will be removed in future versions.
func Roll(expression string) (total int, details string, stats Statistics, err error) {
	// The parser uses panic for error handling. We recover here to turn panics
	// into a regular error return.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid dice expression: %v", r)
			stats = Statistics{}
		}
	}()

	l := NewLexer(expression)
	p := NewParser(l)
	ast := p.Parse()

	total, details, stats = ast.Eval()

	return total, details, stats, nil
}
