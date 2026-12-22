package catalog

import (
	"encoding/json"
	"regexp"
	"testing"
)

func TestInputSchema(t *testing.T) {
	tool := Tool{
		Path: "/things/{id}",
		Params: []Param{
			{Name: "id", Type: ParamString, Description: "ID", Required: true, MaxLength: new(20)},
			{Name: "mode", Type: ParamString, Description: "Mode", Enum: []string{"fast", "deep"}, Default: "fast"},
			{Name: "limit", Type: ParamInteger, Description: "Limit", Min: new(int64(0)), Max: new(int64(25)), Default: int64(0)},
			{Name: "raw", Type: ParamBoolean, Description: "Raw", Default: false},
			{
				Name: "urls", Type: ParamArray, Description: "URLs", Required: true, MinItems: new(1), MaxItems: new(5),
				Items: &Param{Type: ParamString, MaxLength: new(9)},
			},
			{Name: "place", Type: ParamObject, Description: "Place", Properties: []Param{
				{Name: "city", Type: ParamString, Description: "City", Required: true, MaxLength: new(50)},
			}},
		},
	}
	got, err := json.Marshal(tool.InputSchema())
	if err != nil {
		t.Fatal(err)
	}
	const want = `{
		"type": "object",
		"additionalProperties": false,
		"required": ["id", "urls"],
		"properties": {
			"id": {"type": "string", "description": "ID", "maxLength": 20, "pattern": "^[^./\\\\%?#\\x00-\\x1f\\x7f][^/\\\\%?#\\x00-\\x1f\\x7f]*$"},
			"mode": {"type": "string", "description": "Mode", "enum": ["fast", "deep"], "default": "fast"},
			"limit": {"type": "integer", "description": "Limit", "minimum": 0, "maximum": 25, "default": 0},
			"raw": {"type": "boolean", "description": "Raw", "default": false},
			"urls": {"type": "array", "description": "URLs", "minItems": 1, "maxItems": 5, "items": {"type": "string", "maxLength": 9}},
			"place": {
				"type": "object", "description": "Place", "additionalProperties": false, "required": ["city"],
				"properties": {"city": {"type": "string", "description": "City", "maxLength": 50}}
			}
		}
	}`
	if normalised(t, got) != normalised(t, []byte(want)) {
		t.Errorf("schema = %s", got)
	}
}

func normalised(t *testing.T, raw []byte) string {
	t.Helper()
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// The schema must not promise a path value that RequestPath then refuses.
func TestSegmentPatternMatchesRequestPath(t *testing.T) {
	pattern := regexp.MustCompile(segmentPattern)
	tool := Tool{Path: "/find/{q}"}
	values := []string{"", "id-123", "+316", "2001:db8::1", "example.com", "id 1", "é", "a\n", "..", "a.."}
	for r := range rune(0x80) {
		values = append(values, string(r), "a"+string(r), string(r)+"a")
	}
	for _, value := range values {
		_, err := tool.RequestPath(Args{values: map[string]any{"q": value}})
		if allowed := pattern.MatchString(value); allowed != (err == nil) {
			t.Errorf("%q: pattern allows %v, RequestPath says %v", value, allowed, err)
		}
	}
}
