package main

import "fmt"

/* GRAMMAR RULES
program     → function*
function    → "fn" identifier "(" ")" "{" statement* "}"
statement   → "ret" expression ";"
expression  → STRING | INT
*/

type Node interface{}

type Function struct {
	Name string
	Body []Node
}

type Return struct {
	Value Node
}

type IntLiteral struct {
	Value int
}

type StringLiteral struct {
	Value string
}

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{tokens: tokens, pos: 0}
}

func (p *Parser) current() Token {
	return p.tokens[p.pos]
}

func (p *Parser) advance() {
	p.pos++
}

func (p *Parser) expect(t TokenType) Token {
	tok := p.current()
	if tok.Type != t {
		panic(fmt.Sprintf("expected token %d, got %d (%q)", t, tok.Type, tok.Value))
	}
	p.advance()
	return tok
}

func (p *Parser) ParseProgram() []Node {
	nodes := []Node{}
	for p.current().Type != TokenEOF {
		nodes = append(nodes, p.parseFunction())
	}
	return nodes
}

func (p *Parser) parseFunction() Node {
	p.expect(TokenFunction)
	name := p.expect(TokenStringLiteral).Value
	p.expect(TokenOpenBracket)
	p.expect(TokenCloseBracket)
	p.expect(TokenOpenBrace)

	body := []Node{}
	for p.current().Type != TokenCloseBrace {
		body = append(body, p.parseStatement())
	}
	p.expect(TokenCloseBrace)

	return &Function{Name: name, Body: body}
}

func (p *Parser) parseStatement() Node {
	p.expect(TokenReturn)
	value := p.parseExpression()
	p.expect(TokenSemi)
	return &Return{Value: value}
}

func (p *Parser) parseExpression() Node {
	tok := p.current()
	switch tok.Type {
	case TokenIntLiteral:
		p.advance()
		var val int
		fmt.Sscanf(tok.Value, "%d", &val)
		return &IntLiteral{Value: val}
	case TokenStringLiteral:
		p.advance()
		return &StringLiteral{Value: tok.Value}
	default:
		panic(fmt.Sprintf("unexpected token in expression: %d (%q)", tok.Type, tok.Value))
	}
}
