package main

import "strings"

type TokenType int

const (
    TokenFunction     TokenType = iota // "function" keyword
    TokenStringLiteral
    TokenReturn                       // "return" keyword
    TokenIntLiteral
    TokenSemi
    TokenOpenBracket   // ()
    TokenCloseBracket
    TokenOpenBrace     // {}
    TokenCloseBrace
)

type Token struct {
	Type TokenType
	Value string
}

func Tokenize(raw_input string) []Token {
    input := strings.Split(raw_input, " ")
    output := []Token{}

    for i, w := range input {
        switch w {
        case "fn":
            output = append(output, Token{Type: TokenFunction})
            output = append(output, Token{Type: TokenStringLiteral, Value: input[i+1]})
        case "ret":
            output = append(output, Token{Type: TokenReturn})
            output = append(output, Token{Type: TokenIntLiteral, Value: input[i+1]})
        default:
            /* code */
        }
    }

    return output
}