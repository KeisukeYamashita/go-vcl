package schema

// File is the root of the data structure
type File struct {
	Body Body
}

// Body contains multiple attributes and blocks
type Body any

// Attributes are like field of objects
type Attributes map[string]any

// Blocks are block types containing other block
type Blocks []*Block

// Flats are attributes that are not key-value
type Flats []any

// Comments are comment lines
type Comments []string

// Block holds a declaration or anonymous object and its original body text.
type Block struct {
	Type   string
	Labels []string
	Body   *BodyContent
	Source string
}

// BodySchema represents the desired structure of a body.
type BodySchema struct {
	Attributes []AttributeSchema
	Blocks     []BlockHeaderSchema
}

// BodyContent is a content from body
type BodyContent struct {
	Attributes Attributes
	Blocks     Blocks
	Flats      Flats
	Comments   Comments
}

// AttributeSchema is the desired attribute
type AttributeSchema struct {
	Name     string
	Required bool
}

// BlockHeaderSchema is the desired block
type BlockHeaderSchema struct {
	Type       string
	LabelNames []string
	Body       Body
}

// ByType transforms the receiving block sequence into a map from type
// name to block sequences of only that type.
func (bs Blocks) ByType() map[string]Blocks {
	ret := make(map[string]Blocks)
	for _, b := range bs {
		ret[b.Type] = append(ret[b.Type], b)
	}

	return ret
}
