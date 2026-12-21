// Package lexer scans VCL without interpreting the contents of comments or strings.
package lexer

import (
	"strings"

	"github.com/KeisukeYamashita/go-vcl/internal/token"
)

type Lexer struct {
	input                string
	pos, line, lineStart int
}

func NewLexer(input string) *Lexer { return &Lexer{input: input, line: 1} }

// Source returns the input between two token offsets.
func (l *Lexer) Source(start, end int) string { return l.input[start:end] }

func (l *Lexer) peek() byte {
	if l.pos == len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) advance() {
	if l.input[l.pos] == '\n' {
		l.line++
		l.lineStart = l.pos + 1
	}
	l.pos++
}

func letter(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_'
}

func digit(c byte) bool { return '0' <= c && c <= '9' }

func (l *Lexer) NextToken() token.Token {
	for l.pos < len(l.input) && strings.IndexByte(" \t\r\n", l.peek()) >= 0 {
		l.advance()
	}
	t := token.Token{Offset: l.pos, Line: l.line, Column: l.pos - l.lineStart + 1}
	if l.pos == len(l.input) {
		t.Type = token.EOF
		return t
	}
	c := l.peek()
	l.advance()
	switch {
	case letter(c) || c == '.':
		for letter(l.peek()) || digit(l.peek()) || l.peek() == '.' || l.peek() == '-' {
			l.advance()
		}
		t.Literal = l.input[t.Offset:l.pos]
		t.Type = token.LookupIdent(t.Literal)
		return t
	case digit(c):
		t.Type = l.number()
	case c == '"':
		return l.quoted(t)
	case c == '#' || c == '/' && l.peek() == '/':
		t.Type = token.HASH
		if c == '/' {
			l.advance()
			t.Type = token.COMMENTLINE
		}
		start := l.pos
		for l.pos < len(l.input) && l.peek() != '\n' {
			l.advance()
		}
		t.Literal = strings.TrimSpace(l.input[start:l.pos])
		return t
	case c == '/' && l.peek() == '*':
		l.advance()
		t.Type = token.COMMENTBLOCK
		t = l.delimited(t, "*/", "block comment")
		t.Literal = strings.TrimSpace(t.Literal)
		return t
	case strings.IndexByte("=<>!+-*/%~&|", c) >= 0:
		if l.peek() == '=' || c == '!' && l.peek() == '~' || (c == '&' || c == '|') && l.peek() == c {
			l.advance()
		}
		t.Type = token.Type(l.input[t.Offset:l.pos])
	case strings.IndexByte("{}(),;:", c) >= 0:
		t.Type = token.Type(l.input[t.Offset:l.pos])
	default:
		t.Type = token.ILLEGAL
		t.Literal = "unexpected character " + string(c)
		return t
	}
	t.Literal = l.input[t.Offset:l.pos]
	return t
}

func (l *Lexer) number() token.Type {
	kind := token.INT
	for digit(l.peek()) {
		l.advance()
	}
	if l.peek() == '.' && l.pos+1 < len(l.input) && digit(l.input[l.pos+1]) {
		kind = token.FLOAT
		l.advance()
		for digit(l.peek()) {
			l.advance()
		}
	}
	if l.peek() == '%' {
		l.advance()
		return token.PERCENTAGE
	}
	start := l.pos
	for letter(l.peek()) {
		l.advance()
	}
	switch l.input[start:l.pos] {
	case "":
		return kind
	case "ms", "s", "m", "h", "d", "w", "y":
		return token.DURATION
	default:
		return token.ILLEGAL
	}
}

func (l *Lexer) quoted(t token.Token) token.Token {
	start := l.pos
	for l.pos < len(l.input) {
		c := l.peek()
		l.advance()
		if c != '"' {
			continue
		}
		t.Type, t.Literal = token.STRING, l.input[start:l.pos-1]
		// A slash inside the quotes is just part of the string (e.g. a URL).
		if l.peek() == '/' && l.pos+1 < len(l.input) && digit(l.input[l.pos+1]) {
			l.advance()
			for digit(l.peek()) {
				l.advance()
			}
			t.Type, t.Literal = token.CIDR, l.input[t.Offset:l.pos]
		}
		return t
	}
	t.Type, t.Literal = token.ILLEGAL, "unterminated string"
	return t
}

// LongString checks for {"..."} or {tag"..."tag} in a value position.
// Only the parser can distinguish this from the start of a compact ACL body.
func (l *Lexer) LongString(open token.Token) (token.Token, bool) {
	i := l.pos
	for i < len(l.input) && (letter(l.input[i]) || digit(l.input[i])) {
		i++
	}
	if i == len(l.input) || l.input[i] != '"' {
		return open, false
	}
	end := `"` + l.input[l.pos:i] + "}"
	l.pos = i + 1
	open.Type = token.STRING
	return l.delimited(open, end, "long string"), true
}

func (l *Lexer) delimited(t token.Token, end, name string) token.Token {
	start := l.pos
	n := strings.Index(l.input[start:], end)
	if n < 0 {
		l.pos = len(l.input)
		t.Type, t.Literal = token.ILLEGAL, "unterminated "+name
		return t
	}
	t.Literal = l.input[start : start+n]
	for l.pos < start+n+len(end) {
		l.advance()
	}
	return t
}
