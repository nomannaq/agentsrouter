package catalog

// Schema is the part of JSON Schema that describes a tool's parameters.
type Schema struct {
	Type        string   `json:"type"`
	Description string   `json:"description,omitempty"`
	Enum        []string `json:"enum,omitempty"`
	Default     any      `json:"default,omitempty"`
	Minimum     *int64   `json:"minimum,omitempty"`
	Maximum     *int64   `json:"maximum,omitempty"`
	MaxLength   *int     `json:"maxLength,omitempty"`
	Pattern     string   `json:"pattern,omitempty"`
	Items       *Schema  `json:"items,omitempty"`
	MinItems    *int     `json:"minItems,omitempty"`
	MaxItems    *int     `json:"maxItems,omitempty"`

	Properties           map[string]Schema `json:"properties,omitempty"`
	Required             []string          `json:"required,omitempty"`
	AdditionalProperties *bool             `json:"additionalProperties,omitempty"`
}

// segmentPattern allows the values that RequestPath accepts for a placeholder.
const segmentPattern = `^[^./\\%?#\x00-\x1f\x7f][^/\\%?#\x00-\x1f\x7f]*$`

// InputSchema describes the arguments ParseArgs and RequestPath accept.
func (t Tool) InputSchema() Schema {
	schema := objectSchema(t.Params)
	for _, match := range placeholder.FindAllStringSubmatch(t.Path, -1) {
		if param, ok := schema.Properties[match[1]]; ok && param.Type == string(ParamString) {
			param.Pattern = segmentPattern
			schema.Properties[match[1]] = param
		}
	}

	return schema
}

func objectSchema(params []Param) Schema {
	schema := Schema{Type: string(ParamObject), Properties: make(map[string]Schema, len(params)), AdditionalProperties: new(false)}
	for _, p := range params {
		schema.Properties[p.Name] = p.schema()
		if p.Required {
			schema.Required = append(schema.Required, p.Name)
		}
	}

	return schema
}

func (p Param) schema() Schema {
	var schema Schema
	if p.Type == ParamObject {
		schema = objectSchema(p.Properties)
	}
	schema.Type = string(p.Type)
	schema.Description = p.Description
	schema.Enum = p.Enum
	schema.Default = p.Default
	schema.Minimum, schema.Maximum = p.Min, p.Max
	schema.MaxLength = p.MaxLength
	schema.MinItems, schema.MaxItems = p.MinItems, p.MaxItems
	if p.Items != nil {
		schema.Items = new(p.Items.schema())
	}

	return schema
}
