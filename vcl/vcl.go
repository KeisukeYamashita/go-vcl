// Package vcl decodes VCL configuration into Go values.
package vcl

import (
	"github.com/KeisukeYamashita/go-vcl/internal/decoder"
	"github.com/KeisukeYamashita/go-vcl/internal/lexer"
	"github.com/KeisukeYamashita/go-vcl/internal/parser"
)

// Decode reads VCL declarations into a non-nil pointer to a tagged struct or
// map[string]any. It returns the first syntax error or the field conversion
// errors and leaves the destination unchanged on failure.
//
// Struct tags take the form vcl:"name,kind". The default kind is attr.
// Use block for nested declarations, label for positional names, flat for
// unnamed entries, comment for comments, and body for the original block text.
// Decode does not execute subroutines or load imports and includes.
func Decode(bs []byte, val any) []error {
	p := parser.NewParser(lexer.NewLexer(string(bs)))
	prog := p.ParseProgram()
	if errs := p.Errors(); len(errs) != 0 {
		return errs
	}
	return decoder.Decode(prog, val)
}
