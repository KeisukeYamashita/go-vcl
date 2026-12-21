package decoder

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/KeisukeYamashita/go-vcl/internal/schema"
)

type taggedField struct {
	index int
	field string
	name  string
}

type fieldTags struct {
	Attributes, Blocks, Labels, Flats, Comments, Bodies []taggedField
	errors                                              []error
}

func getFieldTags(ty reflect.Type) fieldTags {
	var tags fieldTags
	for i := range ty.NumField() {
		f := ty.Field(i)
		tag := f.Tag.Get("vcl")
		if tag == "" || tag == "-" {
			continue
		}
		if !f.IsExported() {
			tags.errors = append(tags.errors, fmt.Errorf("field %s is unexported", f.Name))
			continue
		}
		name, kind, _ := strings.Cut(tag, ",")
		field := taggedField{i, f.Name, name}
		switch kind {
		case "", "attr":
			tags.Attributes = append(tags.Attributes, field)
		case "block":
			tags.Blocks = append(tags.Blocks, field)
		case "label":
			tags.Labels = append(tags.Labels, field)
		case "flat":
			tags.Flats = append(tags.Flats, field)
		case "comment":
			tags.Comments = append(tags.Comments, field)
		case "body":
			tags.Bodies = append(tags.Bodies, field)
		default:
			tags.errors = append(tags.errors, fmt.Errorf("field %s has unknown vcl tag kind %q", f.Name, kind))
		}
	}
	return tags
}

func blockType(t reflect.Type) reflect.Type {
	if t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func impliedBodySchema(val any) *schema.File {
	body := &schema.BodySchema{}
	file := &schema.File{Body: body}
	ty := reflect.TypeOf(val)
	if ty == nil || blockType(ty).Kind() != reflect.Struct {
		return file
	}
	ty = blockType(ty)
	tags := getFieldTags(ty)
	for _, f := range tags.Attributes {
		body.Attributes = append(body.Attributes, schema.AttributeSchema{
			Name: f.name, Required: ty.Field(f.index).Type.Kind() != reflect.Pointer,
		})
	}
	for _, f := range tags.Blocks {
		elem := blockType(ty.Field(f.index).Type)
		if elem.Kind() != reflect.Struct {
			continue
		}
		header := schema.BlockHeaderSchema{Type: f.name}
		for _, l := range getFieldTags(elem).Labels {
			header.LabelNames = append(header.LabelNames, l.name)
		}
		body.Blocks = append(body.Blocks, header)
	}
	return file
}
