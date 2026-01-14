package dice

import (
	"fmt"
	"math/rand"
	"sort"
)

// ==========================================
// 1. AST 定义 (Abstract Syntax Tree)
// ==========================================

// Expr 是所有 AST 节点的通用接口
type Expr interface {
	Eval() (int, string)
	String() string // 用于打印树结构方便调试
}

// IntegerLiteral 代表纯数字，例如 "2", "5"
type IntegerLiteral struct {
	Value int
}

func (n *IntegerLiteral) Eval() (int, string) {
	return n.Value, fmt.Sprintf("%d", n.Value)
}
func (n *IntegerLiteral) String() string { return fmt.Sprintf("%d", n.Value) }

// DiceExpr 代表掷骰动作，例如 "3d20^", "4dF"
type DiceExpr struct {
	Count     int    // 骰子数量
	Sides     int    // 骰子面数 (IsFudge=true 时忽略)
	IsFudge   bool   // 是否为 FATE/Fudge 骰子
	Keep      string // "all", "high" (^), "low" (v)
	KeepCount int    // 取几个 (默认为 1，如果 Keep != "all")
}

func (n *DiceExpr) Eval() (int, string) {
	rolls := make([]int, n.Count)
	fudgeSymbols := make([]string, n.Count) // 用于 FATE 骰子的显示

	for i := 0; i < n.Count; i++ {
		if n.IsFudge {
			// Fudge: -1, 0, +1
			val := rand.Intn(3) - 1
			rolls[i] = val
			switch val {
			case 1:
				fudgeSymbols[i] = "+"
			case -1:
				fudgeSymbols[i] = "-"
			default:
				fudgeSymbols[i] = "_" // 使用 _ 代表 0/空面，视觉上更清晰
			}
		} else {
			// Standard Dice
			rolls[i] = rand.Intn(n.Sides) + 1
		}
	}

	var result int
	var rollStr string

	if n.IsFudge {
		// Fudge 骰子通常只做累加，极少有取高低的情况
		sum := 0
		for _, r := range rolls {
			sum += r
		}
		result = sum
		rollStr = fmt.Sprintf("[%s]", fmt.Sprintf("%v", fudgeSymbols)[1:len(fmt.Sprintf("%v", fudgeSymbols))-1]) // simple join
	} else {
		// 处理特殊修饰符 ^ (取最大) 和 v (取最小)
		switch n.Keep {
		case "high":
			// Copy for sorting
			sortedRolls := make([]int, len(rolls))
			copy(sortedRolls, rolls)
			sort.Ints(sortedRolls)

			// Take Highest N
			keep := n.KeepCount
			if keep > len(rolls) {
				keep = len(rolls)
			}
			if keep < 0 {
				keep = 0
			}

			// slices are [low:high], so for highest N from sorted (ascending), we want [len-keep : len]
			keptRolls := sortedRolls[len(sortedRolls)-keep:]
			sum := 0
			for _, r := range keptRolls {
				sum += r
			}
			result = sum
			if keep == 1 {
				rollStr = fmt.Sprintf("max%v", rolls)
			} else {
				rollStr = fmt.Sprintf("max%d%v", keep, rolls)
			}

		case "low":
			sortedRolls := make([]int, len(rolls))
			copy(sortedRolls, rolls)
			sort.Ints(sortedRolls)

			// Take Lowest N
			keep := n.KeepCount
			if keep > len(rolls) {
				keep = len(rolls)
			}
			if keep < 0 {
				keep = 0
			}

			// Lowest N from sorted (ascending) are [0 : keep]
			keptRolls := sortedRolls[:keep]
			sum := 0
			for _, r := range keptRolls {
				sum += r
			}
			result = sum
			if keep == 1 {
				rollStr = fmt.Sprintf("min%v", rolls)
			} else {
				rollStr = fmt.Sprintf("min%d%v", keep, rolls)
			}

		default:
			// 默认累加
			sum := 0
			for _, r := range rolls {
				sum += r
			}
			result = sum
			rollStr = fmt.Sprintf("sum%v", rolls)
		}
	}

	return result, rollStr
}

func (n *DiceExpr) String() string {
	if n.IsFudge {
		return fmt.Sprintf("[%ddF]", n.Count)
	}
	suffix := ""
	switch n.Keep {
	case "high":
		if n.KeepCount > 1 {
			suffix = fmt.Sprintf("^%d", n.KeepCount)
		} else {
			suffix = "^"
		}
	case "low":
		if n.KeepCount > 1 {
			suffix = fmt.Sprintf("v%d", n.KeepCount)
		} else {
			suffix = "v"
		}
	}
	return fmt.Sprintf("[%dd%d%s]", n.Count, n.Sides, suffix)
}

// BinaryExpr 代表二元运算，例如 "A + B", "A * B"
type BinaryExpr struct {
	Left  Expr
	Right Expr
	Op    string // "+", "-", "*"
}

func (n *BinaryExpr) Eval() (int, string) {
	lVal, lStr := n.Left.Eval()
	rVal, rStr := n.Right.Eval()

	var res int
	switch n.Op {
	case "+":
		res = lVal + rVal
	case "-":
		res = lVal - rVal
	case "*":
		res = lVal * rVal
	default:
		res = 0
	}

	return res, fmt.Sprintf("(%s %s %s)", lStr, n.Op, rStr)
}

func (n *BinaryExpr) String() string {
	return fmt.Sprintf("(%s %s %s)", n.Left.String(), n.Op, n.Right.String())
}