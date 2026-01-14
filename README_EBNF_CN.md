# 骰子表达式 EBNF (中文版)

本文档定义了 `feishu-dice-bot-go` 项目支持的骰子表达式的扩展巴科斯范式 (EBNF) 语法。

## 语法定义

```ebnf
Expression = Term , { ("+" | "-") , Term } ;

Term       = Factor , { "*" , Factor } ;

Factor     = "(" , Expression , ")"
           | Dice
           | Integer ;

Dice       = [ Integer ] , ("d" | "D") , DiceType , [ Modifier ] ;

DiceType   = "F" | "f" | Integer ;

Modifier   = ( "^" | "v" ) , [ Integer ] ;

Integer    = digit , { digit } ;

digit      = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9" ;
```

## 解释

*   **Expression (表达式)**: 支持加法 (`+`) 和减法 (`-`)，优先级最低。
*   **Term (项)**: 支持乘法 (`*`)，优先级高于加减法。
*   **Factor (因子)**: 可以是括号括起来的表达式、骰子指令或纯整数。
*   **Dice (骰子)**:
    *   可选的前导整数表示 **骰子数量** (若省略默认为 1，例如 `d6` 等同于 `1d6`)。
    *   `d` 或 `D` 作为分隔符。
    *   **DiceType (骰子类型)**:
        *   `F` 或 `f`: 代表 Fudge/FATE 骰子 (-1, 0, +1)。
        *   `Integer`: 代表 N 面标准骰子 (例如 `20` 代表 d20)。
    *   **Modifier (修饰符)** (可选):
        *   `^` 或 `^n`: 取最大的 n 个 (n 默认为 1)。(例如：`4d6^3` 表示投掷 4 个 d6 并取最大的 3 个求和)。
        *   `v` 或 `vn`: 取最小的 n 个 (n 默认为 1)。(例如：`2d20v` 表示投掷 2 个 d20 并取最小的 1 个)。
