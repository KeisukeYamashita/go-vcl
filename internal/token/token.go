// Package token defines VCL tokens and their source positions.
package token

type Token struct {
	Type         Type
	Literal      string
	Offset       int // zero-based byte offset
	Line, Column int // one-based
}

type Type string

const (
	ILLEGAL Type = "ILLEGAL"
	EOF     Type = "EOF"

	IDENT      Type = "IDENT"
	INT        Type = "INT"
	FLOAT      Type = "FLOAT"
	DURATION   Type = "DURATION"
	PERCENTAGE Type = "PERCENTAGE"
	STRING     Type = "STRING"
	CIDR       Type = "CIDR"
	TRUE       Type = "TRUE"
	FALSE      Type = "FALSE"

	ASSIGN    Type = "="
	MATCH     Type = "~"
	PLUS      Type = "+"
	BANG      Type = "!"
	EQUAL     Type = "=="
	AND       Type = "&&"
	OR        Type = "||"
	COMMA     Type = ","
	SEMICOLON Type = ";"
	COLON     Type = ":"
	LPAREN    Type = "("
	RPAREN    Type = ")"
	LBRACE    Type = "{"
	RBRACE    Type = "}"

	HASH         Type = "#"
	COMMENTLINE  Type = "//"
	COMMENTBLOCK Type = "/*"

	IF         Type = "IF"
	ELSE       Type = "ELSE"
	RETURN     Type = "RETURN"
	IMPORT     Type = "IMPORT"
	TABLE      Type = "TABLE"
	ACL        Type = "ACL"
	BACKEND    Type = "BACKEND"
	PROBE      Type = "PROBE"
	SUBROUTINE Type = "SUBROUTINE"
	CALL       Type = "CALL"
	DIRECTOR   Type = "DIRECTOR"
)

var keywords = map[string]Type{
	"sub": SUBROUTINE, "call": CALL, "true": TRUE, "false": FALSE,
	"if": IF, "else": ELSE, "return": RETURN, "table": TABLE,
	"acl": ACL, "backend": BACKEND, "probe": PROBE,
	"import": IMPORT, "director": DIRECTOR,
}

func LookupIdent(s string) Type {
	if t, ok := keywords[s]; ok {
		return t
	}
	return IDENT
}
