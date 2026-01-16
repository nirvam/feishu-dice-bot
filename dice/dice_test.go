package dice

import (
	"fmt"
	"testing"
)

func TestLexer(t *testing.T) {
	input := "3d20^ - (5 + d6) + 4dF"

	expectedTokens := []struct {
		expectedType  TokenType
		expectedValue string
	}{
		{TOKEN_INT, "3"},
		{TOKEN_D, "d"},
		{TOKEN_INT, "20"},
		{TOKEN_HIGH, "^"},
		{TOKEN_MINUS, "-"},
		{TOKEN_LPAREN, "("},
		{TOKEN_INT, "5"},
		{TOKEN_PLUS, "+"},
		{TOKEN_D, "d"},
		{TOKEN_INT, "6"}, // Parser handles implicit 1, Lexer just sees char
		{TOKEN_RPAREN, ")"},
		{TOKEN_PLUS, "+"},
		{TOKEN_INT, "4"},
		{TOKEN_D, "d"},
		{TOKEN_F, "F"},
		{TOKEN_EOF, ""},
	}

	l := NewLexer(input)

	for i, exp := range expectedTokens {
		tok := l.NextToken()
		if tok.Type != exp.expectedType {
			t.Errorf("Test[%d] - Wrong Type. Expected %d, got %d", i, exp.expectedType, tok.Type)
		}
		if tok.Value != exp.expectedValue {
			t.Errorf("Test[%d] - Wrong Value. Expected %q, got %q", i, exp.expectedValue, tok.Value)
		}
	}
}

func TestParser_Structure(t *testing.T) {
	// Use AST String() method to verify tree structure and precedence
	tests := []struct {
		input          string
		expectedString string
	}{
		{
			"1 + 2",
			"(1 + 2)",
		},
		{
			"1 + 2 * 3",
			"(1 + (2 * 3))", // Multiplication priority
		},
		{
			"(1 + 2) * 3",
			"((1 + 2) * 3)", // Parentheses priority
		},
		{
			"3d20^ - 1d4",
			"([3d20^] - [1d4])",
		},
		{
			"d6", // Implicit 1
			"[1d6]",
		},
		{
			"4dF",
			"[4dF]",
		},
		{
			"4dF + 1",
			"([4dF] + 1)",
		},
	}

	for _, tt := range tests {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()

		if ast.String() != tt.expectedString {
			t.Errorf("Parser error for input %q.\nExpected: %s\nGot:      %s",
				tt.input, tt.expectedString, ast.String())
		}
	}
}

func TestEval_Deterministic(t *testing.T) {
	// Test pure math without dice (deterministic results)
	tests := []struct {
		input    string
		expected int
	}{
		{"10 + 5", 15},
		{"10 - 5", 5},
		{"2 * 3 + 4", 10},
		{"2 * (3 + 4)", 14},
		{"2 + 3 * 4 + 5", 19},
	}

	for _, tt := range tests {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()
		result, _, _ := ast.Eval()

		if result != tt.expected {
			t.Errorf("Eval error for %q. Expected %d, got %d", tt.input, tt.expected, result)
		}
	}
}

// TestEval_DiceRange verifies results are within mathematical bounds
func TestEval_DiceRange(t *testing.T) {
	testExprs := []struct {
		input string
		min   int
		max   int
	}{
		{"1d6", 1, 6},
		{"3d6", 3, 18},
		{"1d20+5", 6, 25},
		{"1d1-1", 0, 0},
	}

	for _, tt := range testExprs {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()

		for i := 0; i < 100; i++ {
			res, _, _ := ast.Eval()
			if res < tt.min || res > tt.max {
				t.Errorf("Dice range error for %q. Got %d, expect between %d and %d",
					tt.input, res, tt.min, tt.max)
			}
		}
	}
}

// TestEval_FudgeRange verifies FATE/Fudge dice bounds
func TestEval_FudgeRange(t *testing.T) {
	testExprs := []struct {
		input string
		min   int
		max   int
	}{
		{"4dF", -4, 4},
		{"1dF", -1, 1},
		{"4dF+2", -2, 6},
	}

	for _, tt := range testExprs {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()

		for i := 0; i < 100; i++ {
			res, details, _ := ast.Eval()
			if res < tt.min || res > tt.max {
				t.Errorf("Fudge range error for %q. Got %d, expect between %d and %d. Details: %s",
					tt.input, res, tt.min, tt.max, details)
			}
		}
	}
}

// TestEval_DiceLogic verifies ^ (high) and v (low) logic using deterministic cases
func TestEval_DiceLogic(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"5d1", 5},
		{"5d1^", 1},
		{"5d1v", 1},
		{" (2d1+2)*2", 8},
	}

	for _, tt := range tests {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()
		res, _, _ := ast.Eval()

		if res != tt.expected {
			t.Errorf("Dice Logic error for %q. Expected %d, got %d", tt.input, tt.expected, res)
		}
	}
}

// TestEval_ComplexKeepLogic verifies 'v' takes lower values and '^' takes higher values statistically
func TestEval_ComplexKeepLogic(t *testing.T) {
	highExpr := "2d100^"
	lowExpr := "2d100v"

	pHigh := NewParser(NewLexer(highExpr)).Parse()
	pLow := NewParser(NewLexer(lowExpr)).Parse()

	iterations := 1000
	sumHigh := 0
	sumLow := 0

	for range iterations {
		valHigh, _, _ := pHigh.Eval()
		sumHigh += valHigh
		valLow, _, _ := pLow.Eval()
		sumLow += valLow
	}

	avgHigh := sumHigh / iterations
	avgLow := sumLow / iterations

	if avgHigh <= avgLow {
		t.Errorf("Keep logic seems wrong. AvgHigh (%d) should be > AvgLow (%d)", avgHigh, avgLow)
	}

	fmt.Printf("Stats Check: 2d100^ avg ~%d, 2d100v avg ~%d\n", avgHigh, avgLow)
}

func TestEval_StringFormat(t *testing.T) {
	tests := []struct {
		input          string
		expectedPrefix string
	}{
		{"2d6", "sum["},
		{"2d6^", "max["},
		{"2d6v", "min["},
	}

	for _, tt := range tests {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()
		_, str, _ := ast.Eval()

		if len(str) < len(tt.expectedPrefix) || str[:len(tt.expectedPrefix)] != tt.expectedPrefix {
			t.Errorf("Eval string format error for %q. Expected prefix %q, got %q", tt.input, tt.expectedPrefix, str)
		}
	}
}

func TestRollFunction(t *testing.T) {
	// --- Part 1: Valid Expressions ---
	validTests := []struct {
		input    string
		minTotal int
		maxTotal int
	}{
		{"2d6+3", 2*1 + 3, 2*6 + 3},
		{"d20", 1, 20},
		{" (1d4+1)*2", (1 + 1) * 2, (4 + 1) * 2},
	}

	for _, tt := range validTests {
		for i := 0; i < 50; i++ {
			total, details, _, err := Roll(tt.input)
			if err != nil {
				t.Errorf("Roll(%q) returned an unexpected error: %v", tt.input, err)
				break
			}
			if details == "" {
				t.Errorf("Roll(%q) returned empty details", tt.input)
			}

			if total < tt.minTotal || total > tt.maxTotal {
				t.Errorf("Roll(%q) total out of range. Got %d, expected between %d and %d", tt.input, total, tt.minTotal, tt.maxTotal)
			}
		}
	}

	// --- Part 2: Invalid Expressions ---
	invalidTests := []string{
		"1d",
		"d",
		"++",
		"3d(4)",
		"1 +",
		"1d6-",
	}

	for _, tt := range invalidTests {
		_, _, _, err := Roll(tt)
		if err == nil {
			t.Errorf("Roll(%q) was expected to return an error, but it did not", tt)
		}
	}
}

func TestEval_KeepNLogic(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"5d1^3", 3},  // 5 ones, keep 3 highest -> 3
		{"5d1v2", 2},  // 5 ones, keep 2 lowest -> 2
		{"5d1^0", 0},  // keep 0 -> 0
		{"5d1v0", 0},  // keep 0 -> 0
		{"5d1^10", 5}, // keep 10 (more than available) -> keep all 5 -> 5
		{"5d1v10", 5}, // keep 10 (more than available) -> keep all 5 -> 5
	}

	for _, tt := range tests {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()
		res, _, _ := ast.Eval()

		if res != tt.expected {
			t.Errorf("Keep N Logic error for %q. Expected %d, got %d", tt.input, tt.expected, res)
		}
	}
}

func TestParser_KeepNStructure(t *testing.T) {
	tests := []struct {
		input          string
		expectedString string
	}{
		{
			"4d6^3",
			"[4d6^3]",
		},
		{
			"2d20v1",
			"[2d20v]",
		},
	}

	for _, tt := range tests {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()

		if ast.String() != tt.expectedString {
			t.Errorf("Parser error for input %q.\nExpected: %s\nGot:      %s",
				tt.input, tt.expectedString, ast.String())
		}
	}
}

func TestStatsLogic(t *testing.T) {
	// Case 1: Simple Addition
	// 5d1 (5 ones) + 3d1 (3 ones) -> Total 8 dice, sum 8
	// For d1: 1 == 1 (High++), 1 == 1 (Low++)
	input := "5d1 + 3d1"
	_, _, stats, err := Roll(input)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if stats.DiceCount != 8 {
		t.Errorf("Expected DiceCount 8, got %d", stats.DiceCount)
	}
	if stats.NaturalSum != 8 {
		t.Errorf("Expected NaturalSum 8, got %d", stats.NaturalSum)
	}
	if stats.CriticalHigh != 8 {
		t.Errorf("Expected CriticalHigh 8, got %d", stats.CriticalHigh)
	}
	if stats.CriticalLow != 8 {
		t.Errorf("Expected CriticalLow 8, got %d", stats.CriticalLow)
	}

	// Case 2: Fudge Dice
	inputFudge := "100dF"
	_, _, statsF, errF := Roll(inputFudge)
	if errF != nil {
		t.Fatalf("Unexpected error: %v", errF)
	}
	if statsF.DiceCount != 100 {
		t.Errorf("Expected DiceCount 100, got %d", statsF.DiceCount)
	}
	if statsF.CriticalHigh < 0 || statsF.CriticalLow < 0 {
		t.Errorf("Negative critical counts in Fudge")
	}

	// Case 3: Mixed
	inputMixed := "2d1 + 5"
	_, _, statsM, errM := Roll(inputMixed)
	if errM != nil {
		t.Fatalf("Unexpected error: %v", errM)
	}
	if statsM.DiceCount != 2 {
		t.Errorf("Expected DiceCount 2, got %d", statsM.DiceCount)
	}
	if statsM.NaturalSum != 2 {
		t.Errorf("Expected NaturalSum 2, got %d", statsM.NaturalSum)
	}
}
