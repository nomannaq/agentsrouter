package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// placeholder matches a {name} path segment filled from a parameter.
var placeholder = regexp.MustCompile(`\{([a-zA-Z_][a-zA-Z_0-9]*)\}`)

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
	if !utf8.Valid(raw) {
		return Args{}, ErrInvalidArgs
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	values, err := parseObject(dec, t.Params)
	if err != nil {
		return Args{}, err
	}
	if len(bytes.Trim(raw[dec.InputOffset():], " \t\r\n")) != 0 {
		return Args{}, ErrInvalidArgs
	}
	return Args{values}, nil
}

func (t Tool) exampleArgs() (Args, error) {
	raw, err := json.Marshal(t.Example)
	if err != nil {
		return Args{}, err
	}
	return t.ParseArgs(raw)
}

// RequestPath fills the tool's {name} placeholders with values from args.
// It refuses empty values, leading dots, slashes, backslashes, percent signs,
// question marks, hashes, and ASCII control characters, so a provider cannot
// route the request elsewhere by decoding escapes or normalizing the path.
// All other values are escaped as a single segment.
func (t Tool) RequestPath(args Args) (string, error) {
	if args.values == nil {
		return "", ErrInvalidArgs
	}
	var err error
	path := placeholder.ReplaceAllStringFunc(t.Path, func(m string) string {
		value := args.values[m[1:len(m)-1]]
		if n, ok := value.(int64); ok {
			return strconv.FormatInt(n, 10)
		}
		s, ok := value.(string)
		if !ok || s == "" || strings.HasPrefix(s, ".") || strings.ContainsAny(s, `/\%?#`) ||
			strings.IndexFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
			err = ErrInvalidArgs
			return ""
		}
		return url.PathEscape(s)
	})
	if err != nil {
		return "", err
	}
	return path, nil
}

// RequestQuery encodes the scalar arguments that are not in the path.
func (t Tool) RequestQuery(args Args) (url.Values, error) {
	values, err := t.requestValues(args)
	if err != nil {
		return nil, err
	}
	query := make(url.Values, len(values))
	for name, value := range values {
		switch v := value.(type) {
		case string:
			query.Set(name, v)
		case int64:
			query.Set(name, strconv.FormatInt(v, 10))
		case bool:
			query.Set(name, strconv.FormatBool(v))
		default:
			return nil, fmt.Errorf("%w: query parameter %q must be scalar", ErrInvalidArgs, name)
		}
	}
	return query, nil
}

// RequestBody encodes the validated JSON arguments that are not in the path.
func (t Tool) RequestBody(args Args) ([]byte, error) {
	values, err := t.requestValues(args)
	if err != nil {
		return nil, err
	}
	return json.Marshal(values)
}

func (t Tool) requestValues(args Args) (map[string]any, error) {
	if args.values == nil {
		return nil, ErrInvalidArgs
	}
	values := make(map[string]any, len(args.values)+len(t.Fixed))
	for name, value := range args.values {
		values[name] = value
	}
	for _, match := range placeholder.FindAllStringSubmatch(t.Path, -1) {
		delete(values, match[1])
	}
	for name, value := range t.Fixed {
		values[name] = value
	}
	return values, nil
}

// parseObject reads one JSON object that may hold only the given params,
// then applies their defaults. It rejects unknown and duplicate keys.
func parseObject(dec *json.Decoder, params []Param) (map[string]any, error) {
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, ErrInvalidArgs
	}
	values := make(map[string]any)
	for dec.More() {
		key, err := dec.Token()
		name, ok := key.(string)
		if err != nil || !ok {
			return nil, ErrInvalidArgs
		}
		i := slices.IndexFunc(params, func(p Param) bool { return p.Name == name })
		if i < 0 {
			allowed := make([]string, len(params))
			for j, p := range params {
				allowed[j] = p.Name
			}
			return nil, fmt.Errorf("%w: unknown parameter (allowed: %s)", ErrInvalidArgs, strings.Join(allowed, ", "))
		}
		if _, exists := values[name]; exists {
			return nil, fmt.Errorf("%w: duplicate parameter %q", ErrInvalidArgs, name)
		}
		value, err := params[i].parse(dec)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid parameter %q", ErrInvalidArgs, name)
		}
		values[name] = value
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim('}') {
		return nil, ErrInvalidArgs
	}
	for _, p := range params {
		if _, ok := values[p.Name]; ok {
			continue
		}
		if p.Required {
			return nil, fmt.Errorf("%w: missing parameter %q", ErrInvalidArgs, p.Name)
		}
		if p.Default != nil {
			values[p.Name] = cloneValue(p.Default)
		}
	}
	return values, nil
}

func (p Param) parse(dec *json.Decoder) (any, error) {
	switch p.Type {
	case ParamArray:
		return p.parseArray(dec)
	case ParamObject:
		return parseObject(dec, p.Properties)
	case ParamString, ParamInteger, ParamBoolean:
	default:
		return nil, ErrInvalidArgs
	}
	tok, err := dec.Token()
	if err != nil {
		return nil, ErrInvalidArgs
	}
	value, ok := p.check(tok)
	if !ok {
		return nil, ErrInvalidArgs
	}
	return value, nil
}

func (p Param) parseArray(dec *json.Decoder) (any, error) {
	if tok, err := dec.Token(); err != nil || tok != json.Delim('[') || p.Items == nil || p.MaxItems == nil {
		return nil, ErrInvalidArgs
	}
	items := []any{}
	for dec.More() {
		if len(items) == *p.MaxItems {
			return nil, ErrInvalidArgs
		}
		item, err := p.Items.parse(dec)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if tok, err := dec.Token(); err != nil || tok != json.Delim(']') || (p.MinItems != nil && len(items) < *p.MinItems) {
		return nil, ErrInvalidArgs
	}
	return items, nil
}

// check validates a scalar token, or a default from the catalog.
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
	case ParamArray:
		items, ok := value.([]any)
		if !ok || p.Items == nil || p.MaxItems == nil || len(items) > *p.MaxItems || (p.MinItems != nil && len(items) < *p.MinItems) {
			return nil, false
		}
		for _, item := range items {
			if _, ok := p.Items.check(item); !ok {
				return nil, false
			}
		}
		return cloneValue(items), true
	case ParamObject:
		// A default object from the catalog passes the same checks as a request.
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, false
		}
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.UseNumber()
		object, err := parseObject(dec, p.Properties)
		return object, err == nil
	}
	return nil, false
}
