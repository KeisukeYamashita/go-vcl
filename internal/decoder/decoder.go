// Package decoder maps static VCL declarations to Go values.
package decoder

import (
	"fmt"
	"reflect"

	"github.com/KeisukeYamashita/go-vcl/internal/ast"
	"github.com/KeisukeYamashita/go-vcl/internal/schema"
	"github.com/KeisukeYamashita/go-vcl/internal/traversal"
)

func Decode(program *ast.Program, val any) []error {
	ptr := reflect.ValueOf(val)
	if ptr.Kind() == reflect.Pointer && !ptr.IsNil() {
		dst := ptr.Elem()
		switch dst.Kind() {
		case reflect.Struct:
			return decodeProgramToStruct(program, dst)
		case reflect.Map:
			return decodeProgramToMap(program, dst)
		}
	}
	return []error{fmt.Errorf("vcl: expected a non-nil pointer to a struct or map[string]any, got %T", val)}
}

func decodeProgramToStruct(program *ast.Program, dst reflect.Value) []error {
	root := &schema.Block{Body: traversal.Content(program), Source: program.Source}
	// All decoded pointers and slices are freshly allocated. Commit only the
	// tagged fields so untagged state is never copied or overwritten.
	tmp := reflect.New(dst.Type()).Elem()
	d := decoder{}
	d.structValue(tmp, root, "root")
	if len(d.errors) == 0 {
		for i := range dst.NumField() {
			if tag := dst.Type().Field(i).Tag.Get("vcl"); tag != "" && tag != "-" {
				dst.Field(i).Set(tmp.Field(i))
			}
		}
	}
	return d.errors
}

type decoder struct {
	errors []error
}

func (d *decoder) fail(path string, format string, args ...any) {
	if path == "" {
		path = "root"
	}
	d.errors = append(d.errors, fmt.Errorf("vcl: %s: %s", path, fmt.Sprintf(format, args...)))
}

func (d *decoder) structValue(dst reflect.Value, block *schema.Block, path string) {
	tags := getFieldTags(dst.Type())
	for _, err := range tags.errors {
		d.fail(path, "%s", err)
	}
	body := block.Body
	for i, f := range tags.Labels {
		if i < len(block.Labels) {
			d.scalar(dst.Field(f.index), block.Labels[i], path+"."+f.field)
		}
	}
	for _, f := range tags.Bodies {
		d.scalar(dst.Field(f.index), block.Source, path+"."+f.field)
	}
	for _, f := range tags.Attributes {
		if value, ok := body.Attributes[f.name]; ok {
			d.scalar(dst.Field(f.index), value, path+"."+f.field)
		}
	}
	for _, f := range tags.Comments {
		field := dst.Field(f.index)
		name := path + "." + f.field
		if d.slice(field, len(body.Comments), name) {
			for i, c := range body.Comments {
				d.scalar(field.Index(i), c, fmt.Sprintf("%s[%d]", name, i))
			}
		}
	}
	for _, f := range tags.Flats {
		field := dst.Field(f.index)
		name := path + "." + f.field
		if d.slice(field, len(body.Flats), name) {
			for i, v := range body.Flats {
				item := fmt.Sprintf("%s[%d]", name, i)
				if nested, ok := v.(*schema.Block); ok {
					d.block(field.Index(i), nested, item)
				} else {
					d.scalar(field.Index(i), v, item)
				}
			}
		}
	}
	byType := body.Blocks.ByType()
	for _, f := range tags.Blocks {
		d.blocks(dst.Field(f.index), byType[f.name], path+"."+f.field)
	}
}

func (d *decoder) slice(dst reflect.Value, n int, path string) bool {
	if dst.Kind() != reflect.Slice {
		d.fail(path, "expected a slice, got %s", dst.Type())
		return false
	}
	dst.Set(reflect.MakeSlice(dst.Type(), n, n))
	return true
}

func (d *decoder) blocks(dst reflect.Value, blocks schema.Blocks, path string) {
	if blockType(dst.Type()).Kind() != reflect.Struct {
		d.fail(path, "expected a struct, struct pointer, or slice of either, got %s", dst.Type())
		return
	}
	if dst.Kind() == reflect.Slice {
		d.slice(dst, len(blocks), path)
		for i, b := range blocks {
			d.block(dst.Index(i), b, fmt.Sprintf("%s[%d]", path, i))
		}
		return
	}
	switch len(blocks) {
	case 0:
		// Optional pointer blocks stay nil.
	case 1:
		d.block(dst, blocks[0], path)
	default:
		d.fail(path, "got %d blocks, use a slice for repeated blocks", len(blocks))
	}
}

func indirect(dst reflect.Value) reflect.Value {
	if dst.Kind() == reflect.Pointer {
		dst.Set(reflect.New(dst.Type().Elem()))
		return dst.Elem()
	}
	return dst
}

func (d *decoder) block(dst reflect.Value, b *schema.Block, path string) {
	dst = indirect(dst)
	if dst.Kind() != reflect.Struct {
		d.fail(path, "expected a struct for a block, got %s", dst.Type())
		return
	}
	d.structValue(dst, b, path)
}

func (d *decoder) scalar(dst reflect.Value, value any, path string) {
	dst = indirect(dst)
	src := reflect.ValueOf(value)
	if src.IsValid() && src.Type().AssignableTo(dst.Type()) {
		dst.Set(src)
		return
	}
	// Support named types and narrower numbers without silent overflow.
	switch v := value.(type) {
	case string:
		if dst.Kind() == reflect.String {
			dst.SetString(v)
			return
		}
	case bool:
		if dst.Kind() == reflect.Bool {
			dst.SetBool(v)
			return
		}
	case int64:
		switch dst.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if !dst.OverflowInt(v) {
				dst.SetInt(v)
				return
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if v >= 0 && !dst.OverflowUint(uint64(v)) {
				dst.SetUint(uint64(v))
				return
			}
		}
	case float64:
		if (dst.Kind() == reflect.Float32 || dst.Kind() == reflect.Float64) && !dst.OverflowFloat(v) {
			dst.SetFloat(v)
			return
		}
	}
	d.fail(path, "cannot decode %T into %s", value, dst.Type())
}
