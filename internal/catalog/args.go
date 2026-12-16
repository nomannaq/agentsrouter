package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Args holds only validated, defaulted parameters. Forward its JSON, never
// the caller's raw bytes. Only Tool.ParseArgs constructs valid Args.
type Args struct {
	values map[string]any
}

func (a Args) MarshalJSON() ([]byte, error) {
	if a.values == nil {
		return nil, ErrInvalidArgs
	}
	return json.Marshal(a.values)
}

// ParseArgs validates a single JSON object and applies defaults.
// Marshal the returned Args for forwarding. Invalid input wraps ErrInvalidArgs.
func (t Tool) ParseArgs(raw []byte) (Args, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') || !utf8.Valid(raw) {
		return Args{}, ErrInvalidArgs
	}
	values := make(map[string]any)
	for dec.More() {
		key, err := dec.Token()
		name, ok := key.(string)
		if err != nil || !ok {
			return Args{}, ErrInvalidArgs
		}
		i := slices.IndexFunc(t.Params, func(p Param) bool { return p.Name == name })
		if i < 0 {
			allowed := make([]string, len(t.Params))
			for j, p := range t.Params {
				allowed[j] = p.Name
			}
			return Args{}, fmt.Errorf("%w: unknown parameter (allowed: %s)", ErrInvalidArgs, strings.Join(allowed, ", "))
		}
		if _, exists := values[name]; exists {
			return Args{}, fmt.Errorf("%w: duplicate parameter %q", ErrInvalidArgs, name)
		}
		token, err := dec.Token()
		value, ok := t.Params[i].check(token)
		if err != nil || !ok {
			return Args{}, fmt.Errorf("%w: invalid parameter %q", ErrInvalidArgs, name)
		}
		values[name] = value
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') || len(bytes.Trim(raw[dec.InputOffset():], " \t\r\n")) != 0 {
		return Args{}, ErrInvalidArgs
	}
	for _, p := range t.Params {
		if _, ok := values[p.Name]; ok {
			continue
		}
		if p.Required {
			return Args{}, fmt.Errorf("%w: missing parameter %q", ErrInvalidArgs, p.Name)
		}
		if p.Default != nil {
			values[p.Name] = p.Default
		}
	}
	return Args{values}, nil
}

func (p Param) check(value any) (any, bool) {
	switch p.Type {
	case ParamBoolean:
		b, ok := value.(bool)
		return b, ok
	case ParamString:
		s, ok := value.(string)
		if !ok || (p.MaxLength != nil && utf8.RuneCountInString(s) > *p.MaxLength) {
			return nil, false
		}
		return s, p.Enum == nil || slices.Contains(p.Enum, s)
	case ParamInteger:
		if n, ok := value.(json.Number); ok {
			i, err := n.Int64()
			if err != nil {
				return nil, false
			}
			value = i
		}
		i, ok := value.(int64)
		return i, ok && p.Min != nil && p.Max != nil && i >= *p.Min && i <= *p.Max
	}
	return nil, false
}
