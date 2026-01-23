package dice

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/alecthomas/participle/v2"
	"github.com/alecthomas/participle/v2/lexer"
)

var (
	diceLexer = lexer.MustSimple([]lexer.SimpleRule{
		{Name: "Int", Pattern: `\d+`},
		{Name: "Op", Pattern: `[+*\-()^v!dDfF]`},
		{Name: "Whitespace", Pattern: `\s+`},
	})

	diceParser = participle.MustBuild[Expression](
		participle.Lexer(diceLexer),
		participle.Elide("Whitespace"),
		participle.UseLookahead(2),
	)
)

type Expression struct {
	Left  *Term     `parser:"@@"`
	Right []*OpTerm `parser:"@@*"`
}

type OpTerm struct {
	Operator string `parser:"@('+' | '-')"`
	Term     *Term  `parser:"@@"`
}

type Term struct {
	Left  *Factor     `parser:"@@"`
	Right []*OpFactor `parser:"@@*"`
}

type OpFactor struct {
	Operator string  `parser:"@'*'"`
	Factor   *Factor `parser:"@@"`
}

type Factor struct {
	Dice    *Dice       `parser:"( @@"`
	Number  *int        `parser:"| @Int"`
	SubExpr *Expression `parser:"| '(' @@ ')' )"`
}

type Dice struct {
	Count    *int      `parser:"(@Int)?"`
	Symbol   string    `parser:"@('d' | 'D')"`
	Sides    string    `parser:"(@Int | @('F' | 'f'))"`
	Modifier *Modifier `parser:"@@?"`
	Explode  bool      `parser:"@'!'?"`
}

type Modifier struct {
	Type  string `parser:"@('^' | 'v')"`
	Count *int   `parser:"(@Int)?"`
}

// Eval implementations

func (e *Expression) String() string {
	str := e.Left.String()
	for _, opTerm := range e.Right {
		str = fmt.Sprintf("(%s %s %s)", str, opTerm.Operator, opTerm.Term.String())
	}
	return str
}

func (t *Term) String() string {
	str := t.Left.String()
	for _, opFactor := range t.Right {
		str = fmt.Sprintf("(%s %s %s)", str, opFactor.Operator, opFactor.Factor.String())
	}
	return str
}

func (f *Factor) String() string {
	if f.Dice != nil {
		return f.Dice.String()
	}
	if f.Number != nil {
		return fmt.Sprintf("%d", *f.Number)
	}
	if f.SubExpr != nil {
		return f.SubExpr.String()
	}
	return ""
}

func (d *Dice) String() string {
	count := 1
	if d.Count != nil {
		count = *d.Count
	}

	if strings.ToUpper(d.Sides) == "F" {
		return fmt.Sprintf("[%ddF]", count)
	}

	sides, _ := strconv.Atoi(d.Sides)
	suffix := ""

	if d.Modifier != nil {
		mod := d.Modifier.Type
		if d.Modifier.Count != nil {
			mod += fmt.Sprintf("%d", *d.Modifier.Count)
		}
		suffix += mod
	}

	if d.Explode {
		suffix += "!"
	}

	return fmt.Sprintf("[%dd%d%s]", count, sides, suffix)
}

func (e *Expression) Eval() (int, string, Statistics) {
	val, str, stats := e.Left.Eval()
	for _, opTerm := range e.Right {
		rVal, rStr, rStats := opTerm.Term.Eval()
		switch opTerm.Operator {
		case "+":
			val += rVal
		case "-":
			val -= rVal
		}
		str = fmt.Sprintf("(%s %s %s)", str, opTerm.Operator, rStr)
		stats = stats.Add(rStats)
	}
	return val, str, stats
}

func (t *Term) Eval() (int, string, Statistics) {
	val, str, stats := t.Left.Eval()
	for _, opFactor := range t.Right {
		rVal, rStr, rStats := opFactor.Factor.Eval()
		val *= rVal
		str = fmt.Sprintf("(%s * %s)", str, rStr)
		stats = stats.Add(rStats)
	}
	return val, str, stats
}

func (f *Factor) Eval() (int, string, Statistics) {
	if f.Dice != nil {
		return f.Dice.Eval()
	}
	if f.Number != nil {
		return *f.Number, fmt.Sprintf("%d", *f.Number), Statistics{}
	}
	if f.SubExpr != nil {
		return f.SubExpr.Eval()
	}
	return 0, "", Statistics{}
}

func (d *Dice) Eval() (int, string, Statistics) {
	count := 1
	if d.Count != nil {
		count = *d.Count
	}

	if strings.ToUpper(d.Sides) == "F" {
		return d.evalFudge(count)
	}

	sides, _ := strconv.Atoi(d.Sides)
	if sides <= 0 {
		return 0, "d0", Statistics{}
	}

	var rolls []int
	stats := Statistics{}

	for i := 0; i < count; i++ {
		r, s := d.rollOne(sides)
		rolls = append(rolls, r...)
		stats = stats.Add(s)
	}

	var result int
	var rollStr string

	keep := "all"
	keepCount := 0
	if d.Modifier != nil {
		if d.Modifier.Type == "^" {
			keep = "high"
		} else {
			keep = "low"
		}
		if d.Modifier.Count != nil {
			keepCount = *d.Modifier.Count
		} else {
			keepCount = 1
		}
	}

	switch keep {
	case "high":
		sortedRolls := make([]int, len(rolls))
		copy(sortedRolls, rolls)
		sort.Ints(sortedRolls)
		k := keepCount
		if k > len(rolls) {
			k = len(rolls)
		}
		if k < 0 {
			k = 0
		}
		keptRolls := sortedRolls[len(sortedRolls)-k:]
		sum := 0
		for _, r := range keptRolls {
			sum += r
		}
		result = sum
		if k == 1 {
			rollStr = fmt.Sprintf("max%v", rolls)
		} else {
			rollStr = fmt.Sprintf("max%d%v", k, rolls)
		}
	case "low":
		sortedRolls := make([]int, len(rolls))
		copy(sortedRolls, rolls)
		sort.Ints(sortedRolls)
		k := keepCount
		if k > len(rolls) {
			k = len(rolls)
		}
		if k < 0 {
			k = 0
		}
		keptRolls := sortedRolls[:k]
		sum := 0
		for _, r := range keptRolls {
			sum += r
		}
		result = sum
		if k == 1 {
			rollStr = fmt.Sprintf("min%v", rolls)
		} else {
			rollStr = fmt.Sprintf("min%d%v", k, rolls)
		}
	default:
		sum := 0
		for _, r := range rolls {
			sum += r
		}
		result = sum
		rollStr = fmt.Sprintf("sum%v", rolls)
	}

	return result, rollStr, stats
}

func (d *Dice) rollOne(sides int) ([]int, Statistics) {
	var rolls []int
	stats := Statistics{DiceCount: 1}
	val := rand.Intn(sides) + 1
	rolls = append(rolls, val)
	stats.NaturalSum += val
	if val == sides {
		stats.CriticalHigh++
	}
	if val == 1 {
		stats.CriticalLow++
	}

	if d.Explode && val == sides && sides > 1 {
		extraRolls, extraStats := d.rollOne(sides)
		rolls = append(rolls, extraRolls...)
		// For exploding dice, we only increment DiceCount for the original die?
		// Or every roll? Usually every roll is a die roll.
		// Existing stats logic might need clarification.
		// I'll assume every physical roll is a die roll.
		stats.DiceCount += extraStats.DiceCount
		stats.NaturalSum += extraStats.NaturalSum
		stats.CriticalHigh += extraStats.CriticalHigh
		stats.CriticalLow += extraStats.CriticalLow
	}
	return rolls, stats
}

func (d *Dice) evalFudge(count int) (int, string, Statistics) {
	rolls := make([]int, count)
	fudgeSymbols := make([]string, count)
	stats := Statistics{DiceCount: count}

	for i := 0; i < count; i++ {
		val := rand.Intn(3) - 1
		rolls[i] = val
		stats.NaturalSum += val
		switch val {
		case 1:
			fudgeSymbols[i] = "+"
			stats.CriticalHigh++
		case -1:
			fudgeSymbols[i] = "-"
			stats.CriticalLow++
		default:
			fudgeSymbols[i] = "_"
		}
	}

	sum := 0
	for _, r := range rolls {
		sum += r
	}
	rollStr := fmt.Sprintf("[%s]", strings.Join(fudgeSymbols, " "))
	return sum, rollStr, stats
}

// ParticipleRoll parses and evaluates a dice expression using participle.
func ParticipleRoll(expression string) (total int, details string, stats Statistics, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid dice expression: %v", r)
		}
	}()

	expr, err := diceParser.ParseString("", expression)
	if err != nil {
		return 0, "", Statistics{}, err
	}

	total, details, stats = expr.Eval()
	return total, details, stats, nil
}
