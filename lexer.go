package main

import (
    "strconv"
    "strings"
)

type TokenType int

const (
    TokenFunction TokenType = iota // "fn" keyword
    TokenStringLiteral
    TokenReturn // "ret" keyword
    TokenIntLiteral
    TokenSemi
    TokenOpenBracket // ()
    TokenCloseBracket
    TokenOpenBrace // {}
    TokenCloseBrace
    TokenEOF
)

type Token struct {
    Type  TokenType
    Value string
}

func Tokenize(rawInput string) []Token {
    output := []Token{}
    runes := []rune(rawInput)

    for i := 0; i < len(runes); {
        r := runes[i]

        switch {
        case r == ' ' || r == '\t' || r == '\n' || r == '\r':
            i++ // skip whitespace

        case r == ';':
            output = append(output, Token{Type: TokenSemi, Value: ";"})
            i++

        case r == '(':
            output = append(output, Token{Type: TokenOpenBracket, Value: "("})
            i++

        case r == ')':
            output = append(output, Token{Type: TokenCloseBracket, Value: ")"})
            i++

        case r == '{':
            output = append(output, Token{Type: TokenOpenBrace, Value: "{"})
            i++

        case r == '}':
            output = append(output, Token{Type: TokenCloseBrace, Value: "}"})
            i++

        case r == '"': // string literal
            end := strings.IndexRune(string(runes[i+1:]), '"')
            if end == -1 {
                panic("unterminated string literal")
            }
            end += i + 1
            output = append(output, Token{Type: TokenStringLiteral, Value: string(runes[i+1 : end])})
            i = end + 1

        default: // keyword or identifier/number
            j := i
            for j < len(runes) && !strings.ContainsRune(" \t\n\r;(){}\"", runes[j]) {
                j++
            }
            word := string(runes[i:j])

            switch word {
            case "fn":
                output = append(output, Token{Type: TokenFunction, Value: "fn"})
            case "ret":
                output = append(output, Token{Type: TokenReturn, Value: "ret"})
            default:
                if _, err := strconv.Atoi(word); err == nil {
                    output = append(output, Token{Type: TokenIntLiteral, Value: word})
                } else {
                    output = append(output, Token{Type: TokenStringLiteral, Value: word})
                }
            }
            i = j
        }
    }

    output = append(output, Token{Type: TokenEOF})
    return output
}