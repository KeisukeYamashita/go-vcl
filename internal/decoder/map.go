package decoder

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/KeisukeYamashita/go-vcl/internal/ast"
	"github.com/KeisukeYamashita/go-vcl/internal/schema"
	"github.com/KeisukeYamashita/go-vcl/internal/traversal"
)

func decodeProgramToMap(program *ast.Program, dst reflect.Value) []error {
	if !reflect.TypeFor[map[string]any]().AssignableTo(dst.Type()) {
		return []error{fmt.Errorf("vcl: expected map[string]any, got %s", dst.Type())}
	}
	d := decoder{}
	result := d.object(traversal.Content(program), "")
	if len(d.errors) == 0 {
		dst.Set(reflect.ValueOf(result))
	}
	return d.errors
}

func (d *decoder) object(body *schema.BodyContent, kind string) map[string]any {
	out := make(map[string]any)
	for k, v := range body.Attributes {
		if kind != "table" {
			k = strings.TrimPrefix(k, ".")
		}
		if _, exists := out[k]; exists {
			d.fail(kind, "conflicting attribute %q", k)
			continue
		}
		out[k] = v
	}
	for _, b := range body.Blocks {
		d.insertBlock(out, b)
	}
	// Mixed bodies (e.g. directors) have both named settings and unnamed entries.
	if len(body.Flats) > 0 {
		if _, exists := out[""]; exists {
			d.fail(kind, "empty key conflicts with unnamed entries")
		} else {
			out[""] = d.flatValues(body.Flats)
		}
	}
	return out
}

func (d *decoder) insertBlock(parent map[string]any, b *schema.Block) {
	key := strings.TrimPrefix(b.Type, ".")
	for _, label := range b.Labels {
		if _, ok := parent[key]; !ok {
			parent[key] = make(map[string]any)
		}
		child, ok := parent[key].(map[string]any)
		if !ok {
			d.fail(b.Type, "conflicting label %q", key)
			return
		}
		parent, key = child, label
	}
	if _, ok := parent[key]; ok {
		d.fail(b.Type, "duplicate key %q", key)
		return
	}
	parent[key] = d.blockValue(b)
}

func (d *decoder) blockValue(b *schema.Block) any {
	body := b.Body
	if len(body.Attributes) == 0 && len(body.Blocks) == 0 {
		if b.Type == "sub" {
			return b.Source
		}
		if b.Type == "acl" || len(body.Flats) > 0 {
			return d.flatValues(body.Flats)
		}
	}
	return d.object(body, b.Type)
}

func (d *decoder) flatValues(flats schema.Flats) []any {
	values := make([]any, len(flats))
	for i, v := range flats {
		if b, ok := v.(*schema.Block); ok {
			v = d.blockValue(b)
		}
		values[i] = v
	}
	return values
}
