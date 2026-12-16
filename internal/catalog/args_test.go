package catalog

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	c, err := Load(fixture(valid))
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
