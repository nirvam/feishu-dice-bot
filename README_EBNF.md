# Dice Notation EBNF

This document defines the Extended Backus-Naur Form (EBNF) grammar for the dice rolling expressions supported by the `feishu-dice-bot-go` project.

## Grammar

```ebnf
Expression = Term , { ("+" | "-") , Term } ;

Term       = Factor , { "*" , Factor } ;

Factor     = "(" , Expression , ")"
           | Dice
           | Integer ;

Dice       = [ Integer ] , ("d" | "D") , DiceType , [ Modifier ] , [ "!" ] ;

DiceType   = "F" | "f" | Integer ;

Modifier   = ( "^" | "v" ) , [ Integer ] ;

Integer    = digit , { digit } ;

digit      = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9" ;
```

## Explanations

*   **Expression**: Supports addition (`+`) and subtraction (`-`) with lowest precedence.
*   **Term**: Supports multiplication (`*`) with higher precedence.
*   **Factor**: Can be a parenthesized expression, a dice roll, or a raw integer literal.
*   **Dice**:
    *   Optional leading integer represents the **Dice Count** (defaults to 1 if omitted, e.g., `d6` = `1d6`).
    *   `d` or `D` is the dice separator.
    *   **DiceType**:
        *   `F` or `f`: Represents Fudge/FATE dice (-1, 0, +1).
        *   `Integer`: Represents standard dice with N sides (e.g., `20` for d20).
    *   **Modifier** (Optional):
        *   `^` or `^n`: Keep Highest n (defaults to 1). (e.g., `4d6^3` rolls four d6s and sums the highest 3).
        *   `v` or `vn`: Keep Lowest n (defaults to 1). (e.g., `2d20v` rolls two d20s and takes the lowest 1).
    *   **! (Exploding)** (Optional):
        *   If `!` is appended, the dice will "explode". Whenever the maximum possible value is rolled on a die, it is rolled again and the additional roll is added to the total. (e.g., `d6!` for an exploding six-sided die).
