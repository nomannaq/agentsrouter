package catalog

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	c, err := load(fixture(valid))
	if err != nil {
		t.Fatal(err)
	}
	_, tool, _ := c.Tool("demo", "find")
	for _, tc := range []struct{ raw, param string }{
		{"", ""},
		{"[]", ""},
		{"null", ""},
		{`"secret"`, ""},
		{`{"q":"ok"} {}`, ""},
		{`{"q":"ok"} !`, ""},
		{`{"q":"ok"`, ""},
		{"{}", "q"},
		{`{"q":"ok","q":"secret"}`, "q"},
		{`{"q":"ok","\u0071":"x"}`, "q"},
		{`{"q":"secret"}`, "q"},
		{`{"q":"🙂🙂🙂"}`, "q"},
		{`{"q":null}`, "q"},
		{`{"q":false}`, "q"},
		{`{"q":[]}`, "q"},
		{`{"q":{}}`, "q"},
		{`{"q":"ok","mode":"secret"}`, "mode"},
		{`{"q":"ok","flag":"secret"}`, "flag"},
		{`{"q":"ok","n":0}`, "n"},
		{`{"q":"ok","n":11}`, "n"},
		{`{"q":"ok","n":"2"}`, "n"},
		{`{"q":"ok","n":1.00000000000000001}`, "n"},
		{`{"q":"ok","n":1e0}`, "n"},
		{`{"q":"ok","n":9223372036854775808}`, "n"},
		{`{"q":"ok","auto_parameters":"secret"}`, "q, mode, n, flag"},
		{`{"q":"ok","secret":true}`, "q, mode, n, flag"},
	} {
		_, err := tool.ParseArgs([]byte(tc.raw))
		if !errors.Is(err, ErrInvalidArgs) || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), tc.param) {
			t.Errorf("unexpected error for %s: %v", tc.raw, err)
		}
	}
	args := parse(t, tool, `{"q":"🙂🙂"} `)
	data, err := json.Marshal(args)
	if err != nil || string(data) != `{"flag":false,"mode":"a","n":2,"q":"🙂🙂"}` {
		t.Fatalf("defaulted JSON = %s, %v", data, err)
	}
	*tool.Params[2].Max = 9007199254740993
	args = parse(t, tool, `{"q":"ok","flag":true,"n":9007199254740993}`)
	data, err = json.Marshal(args)
	if err != nil || string(data) != `{"flag":true,"mode":"a","n":9007199254740993,"q":"ok"}` {
		t.Fatalf("exact JSON = %s, %v", data, err)
	}
}

func TestNestedArgs(t *testing.T) {
	data := strings.Replace(valid, "      - {name: flag, type: boolean, default: false, description: Flag}\n",
		"      - {name: tags, type: array, max_items: 2, items: {type: string, enum: [x, y]}, default: [x], description: Tags}\n"+
			"      - {name: opts, type: object, properties: [{name: deep, type: boolean, required: true, description: Deep}, {name: k, type: integer, min: 1, max: 3, default: 1, description: K}], description: Options}\n", 1)
	data = strings.Replace(data, "path: /find", "path: /find/{q}", 1)
	c, err := load(fixture(data))
	if err != nil {
		t.Fatal(err)
	}
	_, tool, _ := c.Tool("demo", "find")
	for _, raw := range []string{
		`{"q":"ok","tags":"x"}`,
		`{"q":"ok","tags":["secret"]}`,
		`{"q":"ok","tags":["x","y","x"]}`,
		`{"q":"ok","tags":[["x"]]}`,
		`{"q":"ok","tags":[1]}`,
		`{"q":"ok","tags":["x"}`,
		`{"q":"ok","opts":{}}`,
		`{"q":"ok","opts":[]}`,
		`{"q":"ok","opts":{"deep":true,"deep":false}}`,
		`{"q":"ok","opts":{"deep":true,"secret":1}}`,
		`{"q":"ok","opts":{"deep":true,"k":4}}`,
		`{"q":"ok","opts":{"deep":true}`,
	} {
		_, err := tool.ParseArgs([]byte(raw))
		if !errors.Is(err, ErrInvalidArgs) || strings.Contains(err.Error(), "secret") {
			t.Errorf("unexpected error for %s: %v", raw, err)
		}
	}
	args := parse(t, tool, `{"q":"ok","tags":[],"opts":{"deep":true}}`)
	out, err := json.Marshal(args)
	if err != nil || string(out) != `{"mode":"a","n":2,"opts":{"deep":true,"k":1},"q":"ok","tags":[]}` {
		t.Fatalf("nested JSON = %s, %v", out, err)
	}
	args = parse(t, tool, `{"q":"ok"}`)
	args.values["tags"].([]any)[0] = "y"
	if out, _ := json.Marshal(parse(t, tool, `{"q":"ok"}`)); !strings.Contains(string(out), `"tags":["x"]`) {
		t.Fatalf("default mutated: %s", out)
	}

	if path, err := tool.RequestPath(args); err != nil || path != "/find/ok" {
		t.Fatalf("RequestPath with parsed arguments = %q, %v", path, err)
	}
	if _, err := tool.RequestPath(Args{}); !errors.Is(err, ErrInvalidArgs) {
		t.Error("accepted zero Args")
	}
}

func TestRequestPathTakesNumbers(t *testing.T) {
	tool := Tool{Path: "/issues/{n}/comments", Params: []Param{{Name: "n", Type: ParamInteger, Required: true, Min: new(int64(1)), Max: new(int64(99))}}}
	args := parse(t, tool, `{"n":42}`)
	if path, err := tool.RequestPath(args); err != nil || path != "/issues/42/comments" {
		t.Errorf("RequestPath = %q, %v", path, err)
	}
	if schema := tool.InputSchema().Properties["n"]; schema.Pattern != "" {
		t.Errorf("a number has the pattern %q", schema.Pattern)
	}
}

func TestRequestPathPlaceholder(t *testing.T) {
	tool := Tool{Path: "/find/{q}"}
	for _, tc := range []struct{ q, want string }{
		{"id-123", "/find/id-123"},
		{"+31612345678", "/find/+31612345678"},
		{"2001:db8::1", "/find/2001:db8::1"},
		{"user_name-1", "/find/user_name-1"},
		{"example.com", "/find/example.com"},
		{"id 1", "/find/id%201"},
		{".", ""},
		{"..", ""},
		{"../admin", ""},
		{"..%2Fadmin", ""},
		{"a/b", ""},
		{`a\b`, ""},
		{"%2e%2e", ""},
		{".hidden", ""},
		{"a?b", ""},
		{"a#b", ""},
		{"a\nb", ""},
		{"a\x00b", ""},
		{"a\x1fb", ""},
		{"a\x7fb", ""},
	} {
		path, err := tool.RequestPath(Args{values: map[string]any{"q": tc.q}})
		if path != tc.want || (tc.want == "" && !errors.Is(err, ErrInvalidArgs)) || (tc.want != "" && err != nil) {
			t.Errorf("RequestPath(%q) = %q, %v", tc.q, path, err)
		}
	}
}

func TestRequestEncodings(t *testing.T) {
	tool := Tool{Path: "/items/{name}"}
	for _, tc := range []struct {
		name, query, body string
		values            map[string]any
		queryError        bool
	}{
		{"scalars", "enabled=false&limit=2&q=a%2Bb", `{"enabled":false,"limit":2,"q":"a+b"}`, map[string]any{"name": "item", "enabled": false, "limit": int64(2), "q": "a+b"}, false},
		{"path only", "", "{}", map[string]any{"name": "item"}, false},
		{"array", "", `{"ids":["a"]}`, map[string]any{"ids": []any{"a"}}, true},
		{"object", "", `{"filter":{"enabled":true}}`, map[string]any{"filter": map[string]any{"enabled": true}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := Args{values: tc.values}
			query, err := tool.RequestQuery(args)
			if (err != nil) != tc.queryError || query.Encode() != tc.query {
				t.Errorf("query = %q, err = %v", query.Encode(), err)
			}
			body, err := tool.RequestBody(args)
			if err != nil || string(body) != tc.body {
				t.Errorf("body = %q, err = %v", body, err)
			}
		})
	}
}

func TestCatalogGETParametersAreScalar(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range c.Tools() {
		if tool.Method != MethodGET {
			continue
		}
		for _, param := range tool.Params {
			switch param.Type {
			case ParamString, ParamInteger, ParamBoolean:
			case ParamArray, ParamObject:
				t.Errorf("%s/%s: GET parameter %s needs a query encoding", tool.ProviderID, tool.ID, param.Name)
			default:
				t.Errorf("%s/%s: unexpected GET parameter type %s", tool.ProviderID, tool.ID, param.Type)
			}
		}
	}
}
