package dice

import (
	"testing"
)

func TestParticipleRoll_Deterministic(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"10 + 5", 15},
		{"10 - 5", 5},
		{"2 * 3 + 4", 10},
		{"2 * (3 + 4)", 14},
		{"2 + 3 * 4 + 5", 19},
		{"(1 + 2) * 3", 9},
	}

	for _, tt := range tests {
		result, _, _, err := ParticipleRoll(tt.input)
		if err != nil {
			t.Errorf("ParticipleRoll(%q) error: %v", tt.input, err)
			continue
		}
		if result != tt.expected {
			t.Errorf("ParticipleRoll(%q) = %d, expected %d", tt.input, result, tt.expected)
		}
	}
}

func TestParticipleRoll_DiceRange(t *testing.T) {
	testExprs := []struct {
		input string
		min   int
		max   int
	}{
		{"1d6", 1, 6},
		{"3d6", 3, 18},
		{"1d20+5", 6, 25},
		{"d6", 1, 6},
		{"4dF", -4, 4},
	}

	for _, tt := range testExprs {
		for i := 0; i < 100; i++ {
			res, _, _, err := ParticipleRoll(tt.input)
			if err != nil {
				t.Errorf("ParticipleRoll(%q) error: %v", tt.input, err)
				break
			}
			if res < tt.min || res > tt.max {
				t.Errorf("ParticipleRoll(%q) out of range: %d", tt.input, res)
			}
		}
	}
}

func TestParticipleRoll_MixCases(t *testing.T) {
	testExprs := []struct {
		input    string
		expected string
	}{
		{"1D6", "[1d6]"},
		{"4DF", "[4dF]"},
		{"4df", "[4dF]"},
		{"4Df", "[4dF]"},
		{"3d20^ - 1d4", "([3d20^] - [1d4])"},
		{"1d6!", "[1d6!]"},
		{"1d6^!", "[1d6^!]"}, // Modifier comes before Explode in grammar
	}

	for _, tt := range testExprs {
		expr, err := diceParser.ParseString("", tt.input)
		if err != nil {
			t.Errorf("ParseString(%q) error: %v", tt.input, err)
			continue
		}
		if expr.String() != tt.expected {
			t.Errorf("ParseString(%q) structure: %s, expected: %s", tt.input, expr.String(), tt.expected)
		}
	}
}

func TestParticipleRoll_KeepLogic(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"5d1^3", 3},
		{"5d1v2", 2},
		{"5d1^", 1},
		{"5d1v", 1},
		{"5d1^10", 5},
	}

	for _, tt := range tests {
		res, _, _, err := ParticipleRoll(tt.input)
		if err != nil {
			t.Errorf("ParticipleRoll(%q) error: %v", tt.input, err)
			continue
		}
		if res != tt.expected {
			t.Errorf("ParticipleRoll(%q) = %d, expected %d", tt.input, res, tt.expected)
		}
	}
}

func TestParticipleRoll_Exploding(t *testing.T) {
	// 1d1! would explode infinitely if not for the sides > 1 check
	// 1d2! can be > 2
	input := "1d2!"
	foundExplosion := false
	for i := 0; i < 100; i++ {
		res, _, stats, err := ParticipleRoll(input)
		if err != nil {
			t.Fatalf("Error: %v", err)
		}
		if res > 2 {
			foundExplosion = true
		}
		if res > 2 && stats.DiceCount <= 1 {
			t.Errorf("Explosion occurred but DiceCount is %d", stats.DiceCount)
		}
	}
	if !foundExplosion {
		t.Errorf("1d2! did not explode in 100 rolls (statistically unlikely but possible, try running again)")
	}

	// 1d1! should not explode and sides check should prevent it
	res1, _, _, _ := ParticipleRoll("1d1!")
	if res1 != 1 {
		t.Errorf("1d1! should be 1, got %d", res1)
	}
}

func TestParticipleRoll_Invalid(t *testing.T) {
	invalidTests := []string{
		"1d",
		"d",
		"++",
		"1 +",
		"1d6-",
	}

	for _, tt := range invalidTests {
		_, _, _, err := ParticipleRoll(tt)
		if err == nil {
			t.Errorf("ParticipleRoll(%q) expected error, got nil", tt)
		}
	}
}

func TestParticipleRoll_Stats(t *testing.T) {
	input := "2d1 + 3d1"
	_, _, stats, err := ParticipleRoll(input)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if stats.DiceCount != 5 {
		t.Errorf("Expected DiceCount 5, got %d", stats.DiceCount)
	}
	if stats.NaturalSum != 5 {
		t.Errorf("Expected NaturalSum 5, got %d", stats.NaturalSum)
	}
}
