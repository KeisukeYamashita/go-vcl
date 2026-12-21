// Package traversal extracts static configuration from a parsed VCL program.
package traversal

import (
	"github.com/KeisukeYamashita/go-vcl/internal/ast"
	"github.com/KeisukeYamashita/go-vcl/internal/schema"
	"github.com/KeisukeYamashita/go-vcl/internal/token"
)

func Content(prog *ast.Program) *schema.BodyContent {
	return convertBody(prog.Statements)
}

func block(name string, expr *ast.BlockExpression) *schema.Block {
	b := &schema.Block{Type: name, Labels: expr.Labels}
	b.Body = convertBody(expr.Blocks.Statements)
	b.Source = expr.Blocks.Source
	return b
}

func convertBody(stmts []ast.Statement) *schema.BodyContent {
	body := &schema.BodyContent{Attributes: make(schema.Attributes)}
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.AssignStatement:
			if obj, ok := s.Value.(*ast.BlockExpression); ok {
				body.Blocks = append(body.Blocks, block(s.Name.Value, obj))
			} else {
				body.Attributes[s.Name.Value] = literal(s.Value)
			}
		case *ast.AssignFieldStatement:
			body.Attributes[s.Name.Value] = literal(s.Value)
		case *ast.ExpressionStatement:
			if expr, ok := s.Expression.(*ast.BlockExpression); ok {
				b := block(expr.TokenLiteral(), expr)
				if expr.Token.Type == token.LBRACE {
					body.Flats = append(body.Flats, b)
				} else {
					body.Blocks = append(body.Blocks, b)
				}
			} else if value := literal(s.Expression); value != nil {
				body.Flats = append(body.Flats, value)
			}
		case *ast.CommentStatement:
			body.Comments = append(body.Comments, s.Value)
		}
	}
	return body
}

// Expressions that require a runtime (such as an if) are available through
// the original block source, not as configuration values.
func literal(expr ast.Expression) any {
	switch x := expr.(type) {
	case *ast.StringLiteral:
		return x.Value
	case *ast.CIDRLiteral:
		return x.Value
	case *ast.PercentageLiteral:
		return x.Value
	case *ast.Identifier:
		return x.Value
	case *ast.BooleanLiteral:
		return x.Value
	case *ast.IntegerLiteral:
		return x.Value
	case *ast.FloatLiteral:
		return x.Value
	case *ast.PrefixExpression:
		if x.Operator == "!" {
			switch entry := x.Right.(type) {
			case *ast.StringLiteral:
				return `!"` + entry.Value + `"`
			case *ast.CIDRLiteral:
				return "!" + entry.Value
			}
		}
	}
	return nil
}
