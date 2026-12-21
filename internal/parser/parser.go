// Package parser parses VCL declarations and the expressions inside them.
package parser

import (
	"fmt"

	"github.com/KeisukeYamashita/go-vcl/internal/ast"
	"github.com/KeisukeYamashita/go-vcl/internal/lexer"
	"github.com/KeisukeYamashita/go-vcl/internal/token"
)

// Limit recursive descent for deeply nested blocks, calls, and unary operators.
const maxDepth = 256

type Parser struct {
	l        *lexer.Lexer
	cur      token.Token
	comments []ast.Statement
	errors   []error
	depth    int
}

func NewParser(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}
	p.take()
	return p
}

func (p *Parser) Errors() []error { return p.errors }

// Stop at the first syntax error. Parsing a partial declaration as a new
// statement could turn its contents into attributes of the enclosing block.
func (p *Parser) fail(t token.Token, format string, args ...any) {
	if len(p.errors) == 0 {
		p.errors = append(p.errors, fmt.Errorf("vcl:%d:%d: %s", t.Line, t.Column, fmt.Sprintf(format, args...)))
	}
	p.cur.Type = token.EOF
}

// take consumes one non-comment token. Comments may also appear inside
// statements, so collect them for the enclosing body as we scan.
func (p *Parser) take() token.Token {
	prev := p.cur
	for len(p.errors) == 0 {
		p.cur = p.l.NextToken()
		switch p.cur.Type {
		case token.HASH, token.COMMENTLINE, token.COMMENTBLOCK:
			p.comments = append(p.comments, &ast.CommentStatement{Token: p.cur, Value: p.cur.Literal})
		case token.ILLEGAL:
			p.fail(p.cur, "%s", p.cur.Literal)
		default:
			return prev
		}
	}
	return prev
}

func (p *Parser) accept(kind token.Type) bool {
	if p.cur.Type != kind {
		return false
	}
	p.take()
	return true
}

func (p *Parser) expect(kind token.Type) {
	if !p.accept(kind) {
		p.fail(p.cur, "expected %s, got %s", kind, p.cur.Type)
	}
}

func (p *Parser) ParseProgram() *ast.Program {
	stmts := p.statements(token.EOF, "")
	return &ast.Program{Statements: stmts, Source: p.l.Source(0, p.cur.Offset)}
}

func (p *Parser) statements(end, scope token.Type) []ast.Statement {
	var stmts []ast.Statement
	for {
		stmts = append(stmts, p.comments...)
		p.comments = nil
		if p.cur.Type == end || p.cur.Type == token.EOF {
			return stmts
		}
		stmt := p.statement(scope)
		if stmt != nil && len(p.errors) == 0 {
			stmts = append(stmts, stmt)
		}
	}
}

func (p *Parser) block(scope token.Type) *ast.BlockStatement {
	open := p.cur
	if p.depth >= maxDepth {
		p.fail(open, "nesting limit exceeded")
		return nil
	}
	if open.Type != token.LBRACE {
		p.fail(open, "expected {, got %s", open.Type)
		return nil
	}
	// Comments before the opening brace belong to the outer body.
	outer := p.comments
	p.comments = nil
	p.take()
	p.depth++
	stmts := p.statements(token.RBRACE, scope)
	p.depth--
	if p.cur.Type != token.RBRACE {
		p.fail(open, "unterminated block, expected }")
		return nil
	}
	close := p.take()
	p.comments = append(outer, p.comments...)
	return &ast.BlockStatement{Token: open, Statements: stmts, Source: p.l.Source(open.Offset+1, close.Offset)}
}

func (p *Parser) declaration() ast.Statement {
	name := p.take()
	expr := &ast.BlockExpression{Token: name}
	if p.cur.Type != token.IDENT && p.cur.Type != token.STRING {
		p.fail(p.cur, "expected a name after %s", name.Literal)
		return nil
	}
	expr.Labels = []string{p.take().Literal}
	if name.Type == token.SUBROUTINE && p.accept(token.LPAREN) {
		// Parameters are local to the subroutine, not declaration labels.
		if p.cur.Type != token.RPAREN {
			for {
				p.expect(token.IDENT) // type
				p.expect(token.IDENT) // parameter name
				if !p.accept(token.COMMA) {
					break
				}
			}
		}
		p.expect(token.RPAREN)
	}
	for p.cur.Type == token.IDENT || p.cur.Type == token.STRING {
		if len(expr.Labels) == maxDepth {
			p.fail(p.cur, "too many block labels")
			return nil
		}
		expr.Labels = append(expr.Labels, p.take().Literal)
	}
	if name.Type == token.BACKEND && len(expr.Labels) == 2 && expr.Labels[1] == "none" && p.accept(token.SEMICOLON) {
		expr.Blocks = &ast.BlockStatement{}
	} else {
		expr.Blocks = p.block(name.Type)
		p.accept(token.SEMICOLON)
	}
	return &ast.ExpressionStatement{Token: name, Expression: expr}
}

func (p *Parser) statement(scope token.Type) ast.Statement {
	start := p.cur
	if scope == token.TABLE && start.Type != token.STRING && start.Type != token.LBRACE {
		p.fail(start, "expected a quoted table key")
		return nil
	}
	switch start.Type {
	case token.ACL, token.BACKEND, token.DIRECTOR, token.PROBE, token.SUBROUTINE, token.TABLE:
		return p.declaration()
	case token.LBRACE:
		if scope != token.TABLE {
			return &ast.ExpressionStatement{Token: start, Expression: &ast.BlockExpression{Token: start, Blocks: p.block(scope)}}
		}
	case token.IF:
		return &ast.ExpressionStatement{Token: start, Expression: p.conditional()}
	case token.CALL:
		p.take()
		if p.cur.Type != token.IDENT {
			p.fail(p.cur, "expected subroutine name after call")
			return nil
		}
		call := p.primary()
		p.expect(token.SEMICOLON)
		return &ast.CallStatement{Token: start, CallValue: call}
	case token.RETURN:
		p.take()
		stmt := &ast.ReturnStatement{Token: start}
		if p.cur.Type != token.SEMICOLON {
			stmt.ReturnValue = p.expression(0)
		}
		p.expect(token.SEMICOLON)
		return stmt
	case token.IMPORT:
		return p.command()
	case token.IDENT:
		switch start.Literal {
		case "vcl", "include", "set", "unset", "remove", "log", "error", "synthetic", "synthetic.base64", "declare", "new", "ban", "hash_data", "restart":
			return p.command()
		}
	}

	left := p.expression(0)
	if scope == token.TABLE || p.cur.Type == token.COLON {
		key, ok := left.(*ast.StringLiteral)
		if !ok {
			p.fail(start, "expected a quoted table key")
			return nil
		}
		p.expect(token.COLON)
		value := p.value("")
		p.terminate(token.COMMA)
		return &ast.AssignFieldStatement{Token: start, Name: &ast.Identifier{Token: key.Token, Value: key.Value}, Value: value}
	}
	if p.accept(token.ASSIGN) {
		id, ok := left.(*ast.Identifier)
		if !ok {
			p.fail(start, "expected an attribute name before =")
			return nil
		}
		return p.assignment(id)
	}
	if scope == token.BACKEND || scope == token.PROBE || scope == token.LBRACE {
		p.fail(start, "expected an attribute assignment")
	}
	p.terminate(token.SEMICOLON)
	return &ast.ExpressionStatement{Token: start, Expression: left}
}

func (p *Parser) assignment(id *ast.Identifier) ast.Statement {
	stmt := &ast.AssignStatement{Token: id.Token, Name: id}
	if p.cur.Type == token.LBRACE && !p.longString() {
		stmt.Value = &ast.BlockExpression{Token: p.cur, Blocks: p.block(token.LBRACE)}
		p.accept(token.SEMICOLON)
	} else {
		stmt.Value = p.value(id.Value)
		p.terminate(token.SEMICOLON)
	}
	return stmt
}

// Allow the final separator to be omitted, as in the original Decode API.
func (p *Parser) terminate(sep token.Type) {
	if p.cur.Type != token.RBRACE && p.cur.Type != token.EOF {
		p.expect(sep)
	}
}

func (p *Parser) identifier() *ast.Identifier {
	t := p.cur
	p.expect(token.IDENT)
	return &ast.Identifier{Token: t, Value: t.Literal}
}

func (p *Parser) conditional() *ast.IfExpression {
	first := &ast.IfExpression{}
	for branch := first; ; branch = branch.ElseIf {
		branch.Token = p.take()
		p.expect(token.LPAREN)
		branch.Condition = p.expression(0)
		p.expect(token.RPAREN)
		branch.Consequence = p.block(token.SUBROUTINE)
		if p.accept(token.ELSE) {
			if p.cur.Type != token.IF {
				branch.Alternative = p.block(token.SUBROUTINE)
				return first
			}
		} else if p.cur.Type != token.IDENT || (p.cur.Literal != "elseif" && p.cur.Literal != "elsif") {
			return first
		}
		branch.ElseIf = &ast.IfExpression{}
	}
}

// Runtime statements are parsed for structure but never executed. In
// particular, "set" must not overwrite a static configuration attribute.
func (p *Parser) command() ast.Statement {
	t := p.take()
	cmd := &ast.CommandStatement{Token: t}
	minArgs := 1
	switch t.Literal {
	case "restart":
		minArgs = 0
	case "set", "new":
		minArgs = 2
		cmd.Args = append(cmd.Args, p.identifier())
		switch p.cur.Type {
		case "=", "+=", "-=", "*=", "/=", "%=":
			p.take()
		default:
			p.fail(p.cur, "expected assignment after %s", t.Literal)
		}
	}
	for p.cur.Type != token.SEMICOLON && p.cur.Type != token.EOF && p.cur.Type != token.RBRACE {
		cmd.Args = append(cmd.Args, p.expression(0))
	}
	if len(cmd.Args) < minArgs {
		p.fail(p.cur, "missing argument for %s", t.Literal)
	}
	p.expect(token.SEMICOLON)
	return cmd
}
