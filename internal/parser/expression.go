package parser

import (
	"strconv"
	"strings"

	"github.com/KeisukeYamashita/go-vcl/internal/ast"
	"github.com/KeisukeYamashita/go-vcl/internal/token"
)

// Values in declarations must be decodable without a running VCL engine.
func (p *Parser) value(name string) ast.Expression {
	start := p.cur
	expr := p.expression(0)
	switch v := expr.(type) {
	case *ast.StringLiteral:
		// A probe request can consist of adjacent quoted HTTP lines.
		if name == ".request" && p.cur.Type == token.STRING {
			lines := []string{v.Value}
			for p.cur.Type == token.STRING {
				lines = append(lines, p.take().Literal)
			}
			v.Value = strings.Join(lines, "\r\n")
		}
	case *ast.Identifier, *ast.BooleanLiteral, *ast.IntegerLiteral, *ast.FloatLiteral,
		*ast.PercentageLiteral, *ast.CIDRLiteral:
	default:
		p.fail(start, "expected a literal or identifier as a configuration value")
	}
	return expr
}

func (p *Parser) longString() bool {
	str, ok := p.l.LongString(p.cur)
	if ok {
		p.cur = str
		if str.Type == token.ILLEGAL {
			p.fail(str, "%s", str.Literal)
		}
	}
	return ok
}

var precedence = map[token.Type]int{
	token.OR: 1, token.AND: 2,
	token.EQUAL: 3, "!=": 3, token.MATCH: 3, "!~": 3, "<": 3, ">": 3, "<=": 3, ">=": 3,
	token.PLUS: 4, "-": 4,
	"*": 5, "/": 5, "%": 5,
}

func (p *Parser) expression(minPrec int) ast.Expression {
	if p.depth >= maxDepth {
		p.fail(p.cur, "nesting limit exceeded")
		return nil
	}
	p.depth++
	left := p.primary()
	for precedence[p.cur.Type] > minPrec {
		op := p.take()
		right := p.expression(precedence[op.Type])
		left = &ast.InfixExpression{Token: op, Operator: op.Literal, Left: left, Right: right}
	}
	p.depth--
	return left
}

func (p *Parser) primary() ast.Expression {
	if p.cur.Type == token.LBRACE {
		p.longString()
	}
	t := p.take()
	switch t.Type {
	case token.IDENT, token.IF:
		if p.accept(token.LPAREN) {
			call := &ast.FunctionCall{Token: t}
			if p.cur.Type != token.RPAREN {
				for {
					call.Args = append(call.Args, p.expression(0))
					if !p.accept(token.COMMA) {
						break
					}
				}
			}
			p.expect(token.RPAREN)
			return call
		}
		return &ast.Identifier{Token: t, Value: t.Literal}
	case token.STRING, token.DURATION:
		return &ast.StringLiteral{Token: t, Value: t.Literal}
	case token.CIDR:
		return &ast.CIDRLiteral{Token: t, Value: t.Literal}
	case token.PERCENTAGE:
		return &ast.PercentageLiteral{Token: t, Value: t.Literal}
	case token.TRUE, token.FALSE:
		return &ast.BooleanLiteral{Token: t, Value: t.Type == token.TRUE}
	case token.INT:
		n, err := strconv.ParseInt(t.Literal, 10, 64)
		if err != nil {
			p.fail(t, "invalid integer %q", t.Literal)
		}
		return &ast.IntegerLiteral{Token: t, Value: n}
	case token.FLOAT:
		f, err := strconv.ParseFloat(t.Literal, 64)
		if err != nil {
			p.fail(t, "invalid float %q", t.Literal)
		}
		return &ast.FloatLiteral{Token: t, Value: f}
	case token.LPAREN:
		expr := p.expression(0)
		p.expect(token.RPAREN)
		return expr
	case token.BANG, "-":
		right := p.expression(5)
		if t.Type == "-" {
			switch v := right.(type) {
			case *ast.IntegerLiteral:
				v.Value = -v.Value
				return v
			case *ast.FloatLiteral:
				v.Value = -v.Value
				return v
			}
		}
		return &ast.PrefixExpression{Token: t, Operator: t.Literal, Right: right}
	default:
		p.fail(t, "expected an expression, got %s", t.Type)
		return nil
	}
}
