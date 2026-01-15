package dice

import (
	"fmt"
	"testing"
)

// ==========================================
// 1. Lexer Tests (词法分析测试)
// ==========================================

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
		{TOKEN_INT, "6"}, // Parser 会处理这里的隐含 1，但 Lexer 只看字符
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

// ==========================================
// 2. Parser Tests (语法分析/AST结构测试)
// ==========================================

func TestParser_Structure(t *testing.T) {
	// 我们利用 AST 的 String() 方法来验证树的结构是否正确
	// 这尤其能验证优先级是否正确处理（乘法优先于加法）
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
			"(1 + (2 * 3))", // 乘法应该在内部被优先组合
		},
		{
			"(1 + 2) * 3",
			"((1 + 2) * 3)", // 括号改变优先级
		},
		{
			"3d20^ - 1d4",
			"([3d20^] - [1d4])",
		},
		{
			"d6", // 测试隐含的 1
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

// ==========================================
// 3. Evaluator Tests (确定性计算测试)
// ==========================================

func TestEval_Deterministic(t *testing.T) {
	// 测试纯数学部分，不包含骰子，结果必须是固定的
	tests := []struct {
		input    string
		expected int
	}{
		{"10 + 5", 15},
		{"10 - 5", 5},
		{"2 * 3 + 4", 10},
		{"2 * (3 + 4)", 14},
		{"2 + 3 * 4 + 5", 19}, // 2 + 12 + 5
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

// ==========================================
// 4. Evaluator Tests (随机性/骰子测试)
// ==========================================

// TestEval_DiceRange 验证结果是否在数学可能范围内
func TestEval_DiceRange(t *testing.T) {
	// 这是一个模糊测试，运行多次确保没有越界

	testExprs := []struct {
		input string
		min   int
		max   int
	}{
		{"1d6", 1, 6},
		{"3d6", 3, 18}, // 最小 1+1+1，最大 6+6+6
		{"1d20+5", 6, 25},
		{"1d1-1", 0, 0}, // 1-1
	}

	for _, tt := range testExprs {
		l := NewLexer(tt.input)
		p := NewParser(l)
		ast := p.Parse()

		// 每个表达式跑 100 次，确保不越界
		for i := 0; i < 100; i++ {
			res, _, _ := ast.Eval()
			if res < tt.min || res > tt.max {
				t.Errorf("Dice range error for %q. Got %d, expect between %d and %d",
					tt.input, res, tt.min, tt.max)
			}
		}
	}
}

// TestEval_FudgeRange 验证 FATE/Fudge 骰子范围
func TestEval_FudgeRange(t *testing.T) {
	testExprs := []struct {
		input string
		min   int
		max   int
	}{
		{"4dF", -4, 4},       // 4个骰子，全-1到全+1
		{"1dF", -1, 1},
		{"4dF+2", -2, 6},     // -4+2 到 4+2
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

// TestEval_DiceLogic 验证 ^ (取最大) 和 v (取最小) 的逻辑正确性
func TestEval_DiceLogic(t *testing.T) {
	// 策略：使用极端的骰子面数和数量来大概率验证逻辑。
	// 例如：10个d100取最大值，结果应该非常接近100，肯定比平均值大。
	// 但为了单元测试的严谨性，我们这里使用一种技巧：
	// 我们可以构造一种必定显现差异的情况，或者直接大量运行统计。

	// 这里我们使用 "确定性" 验证逻辑：
	// 10d1^ (10个面数为1的骰子，结果必然是1)
	// 真正的逻辑验证最好在 DiceExpr 内部 Mock 随机数生成器，
	// 但鉴于我们在写黑盒测试，我们测试边界情况。

	tests := []struct {
		input    string
		expected int
	}{
		{"5d1", 5},
		{"5d1^", 1},
		{"5d1v", 1},
		{" (2d1+2)*2", 8}, // (2+2)*2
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

// TestEval_ComplexKeepLogic 是一个统计学测试
// 用来验证 'v' 确实取了较小的值，'^' 确实取了较大的值
func TestEval_ComplexKeepLogic(t *testing.T) {
	// 投 2d100 取最大。如果逻辑写成了取最小，平均值会很低。
	// 2d100 取最大的期望值约为 67。
	// 2d100 取最小的期望值约为 33。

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

	// 验证 High 的平均值显著大于 Low 的平均值
	if avgHigh <= avgLow {
		t.Errorf("Keep logic seems wrong. AvgHigh (%d) should be > AvgLow (%d)", avgHigh, avgLow)
	}

	fmt.Printf("Stats Check: 2d100^ avg ~%d, 2d100v avg ~%d\n", avgHigh, avgLow)
}

// TestEval_StringFormat verifies the string output format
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

		// Use strings.HasPrefix would be better but I'll stick to basic go as I don't want to add imports if not needed.
		// Wait, imports are at top. I should use manual check or add import if needed.
		// "strings" is not imported in this file. I will use slice checking.
		if len(str) < len(tt.expectedPrefix) || str[:len(tt.expectedPrefix)] != tt.expectedPrefix {
			t.Errorf("Eval string format error for %q. Expected prefix %q, got %q", tt.input, tt.expectedPrefix, str)
		}
	}
}

// ==========================================
// 5. Roller Tests (完整功能测试)
// ==========================================

func TestRollFunction(t *testing.T) {
	// --- Part 1: Valid Expressions ---
	validTests := []struct {
		input    string
		minTotal int
		maxTotal int
	}{
		{"2d6+3", 2*1 + 3, 2*6 + 3}, // 5 to 15
		{"d20", 1, 20},
		{" (1d4+1)*2", (1 + 1) * 2, (4 + 1) * 2}, // 4 to 10
	}

	for _, tt := range validTests {
		// Run multiple times to check statistical range
		for i := 0; i < 50; i++ {
			total, details, _, err := Roll(tt.input)
			if err != nil {
				t.Errorf("Roll(%q) returned an unexpected error: %v", tt.input, err)
				break // No need to continue if it errors
			}
			// Just verify details is not empty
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

// ==========================================
// 6. Keep N Logic Tests (New Feature)
// ==========================================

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

// ==========================================
// 7. Statistics Logic Tests (New Feature)
// ==========================================

func TestStatsLogic(t *testing.T) {
	// Test that statistics are correctly aggregated
	// We use "d1" to ensure deterministic outcomes where possible

	// Case 1: Simple Addition
	// 5d1 (5 ones) + 3d1 (3 ones) -> Total 8 dice, sum 8, 8 criticals (1 on d1 is both max and min?)
	// Note: For d1, 1 is max (1) and min (1). So both counters should increment?
	// Logic in ast.go:
	// if val == n.Sides { stats.CriticalHigh++ }
	// if val == 1 { stats.CriticalLow++ }
	// For d1: 1 == 1 (High++), 1 == 1 (Low++). Yes.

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
	// 4dF. 4 dice.
	// Critical High: +1 (val 1)
	// Critical Low: -1 (val -1)
	inputFudge := "100dF" // roll many to likely get some +/-
	_, _, statsF, errF := Roll(inputFudge)
	if errF != nil {
		t.Fatalf("Unexpected error: %v", errF)
	}
	if statsF.DiceCount != 100 {
		t.Errorf("Expected DiceCount 100, got %d", statsF.DiceCount)
	}
	// Verify that CriticalHigh + CriticalLow + Blanks = 100
	// We can't verify exact counts, but we can verify logic consistency if we could access blanks,
	// but we only track High/Low.
	// Just ensure they are >= 0.
	if statsF.CriticalHigh < 0 || statsF.CriticalLow < 0 {
		t.Errorf("Negative critical counts in Fudge")
	}

	// Case 3: Mixed
	// 2d1 + 5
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