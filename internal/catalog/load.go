package catalog

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"time"

	"go.yaml.in/yaml/v4"
)

type Catalog struct {
	providers map[string]Provider
}

//go:embed tools/*.yaml
var files embed.FS

// Load returns the read-only catalog of the providers built into the program.
func Load() (*Catalog, error) {
	providers, err := fs.Sub(files, "tools")
	if err != nil {
		return nil, fmt.Errorf("catalog: open providers: %w", err)
	}
	return load(providers)
}

// load validates all root *.yaml files.
// An empty catalog or any invalid provider fails the entire load.
func load(fsys fs.FS) (*Catalog, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, fmt.Errorf("catalog: list files: %w", err)
	}
	if len(names) == 0 {
		return nil, errors.New("catalog: no provider files")
	}
	now := time.Now().UTC()
	providers := make(map[string]Provider)
	var errs []error
	for _, name := range names {
		p, err := readProvider(fsys, name)
		if err != nil {
			errs = append(errs, fmt.Errorf("catalog: %s: %w", name, err))
			continue
		}
		if _, ok := providers[p.ID]; ok {
			errs = append(errs, fmt.Errorf("catalog: %s: duplicate provider %q", name, p.ID))
			continue
		}
		normalize(&p)
		errs = append(errs, validate(name, p, now)...)
		providers[p.ID] = p
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return &Catalog{providers: providers}, nil
}

func readProvider(fsys fs.FS, name string) (Provider, error) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return Provider{}, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var p Provider
	if err := dec.Decode(&p); err != nil {
		return Provider{}, err
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return Provider{}, errors.New("expected a single YAML document")
	}
	// Check the original YAML types and field presence before string coercion.
	var raw struct {
		Auth  map[string]any
		Tools []struct{ Headers map[string]any }
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return Provider{}, err
	}
	if _, present := raw.Auth["secret"]; present && p.Auth.Type != AuthBasic {
		return Provider{}, errors.New("auth.secret requires basic auth")
	}
	if _, present := raw.Auth["name"]; present && p.Auth.Type == AuthBasic {
		return Provider{}, errors.New("basic forbids auth.name")
	}
	for i, tool := range raw.Tools {
		for name, value := range tool.Headers {
			if _, ok := value.(string); !ok {
				return Provider{}, fmt.Errorf("tool %q: fixed header %q must be a YAML string", p.Tools[i].ID, name)
			}
		}
	}
	return p, nil
}

func normalize(p *Provider) {
	if p.Approval.BYOK == "" {
		p.Approval.BYOK = BYOKUnknown
	}
	if p.Approval.Resale == "" {
		p.Approval.Resale = ResaleNone
	}
	for i := range p.Tools {
		p.Tools[i].ProviderID = p.ID
		normalizeParams(p.Tools[i].Params)
		if p.Tools[i].Pricing.Free && p.Tools[i].Pricing.Price == nil {
			p.Tools[i].Pricing.Price = []PriceLine{} // so that JSON says [] and not null
		}
		for name, value := range p.Tools[i].Fixed {
			p.Tools[i].Fixed[name] = normalizeValue(value)
		}
	}
}

// normalizeParams converts YAML's native integers in defaults to the int64 ParseArgs stores.
func normalizeParams(params []Param) {
	for i := range params {
		p := &params[i]
		p.Default = normalizeValue(p.Default)
		if p.Items != nil {
			items := []Param{*p.Items}
			normalizeParams(items)
			p.Items = &items[0]
		}
		normalizeParams(p.Properties)
	}
}

func normalizeValue(v any) any {
	switch v := v.(type) {
	case int:
		return int64(v)
	case []any:
		for i := range v {
			v[i] = normalizeValue(v[i])
		}
	}
	return v
}

// Without returns the catalog without some providers, such as those people
// can't sign in to because this server isn't set up for it.
func (c *Catalog) Without(ids ...string) *Catalog {
	providers := maps.Clone(c.providers)
	for _, id := range ids {
		delete(providers, id)
	}
	return &Catalog{providers: providers}
}

// Tools returns copies ordered by provider ID, then by position in the file.
func (c *Catalog) Tools() []Tool {
	var out []Tool
	for _, id := range slices.Sorted(maps.Keys(c.providers)) {
		for _, t := range c.providers[id].Tools {
			out = append(out, t.clone())
		}
	}
	return out
}

// Providers returns copies ordered by provider ID.
func (c *Catalog) Providers() []Provider {
	out := make([]Provider, 0, len(c.providers))
	for _, id := range slices.Sorted(maps.Keys(c.providers)) {
		provider, _ := c.Provider(id)
		out = append(out, provider)
	}
	return out
}

// Provider returns a copy of the provider, or false if the ID is unknown.
func (c *Catalog) Provider(id string) (Provider, bool) {
	p, ok := c.providers[id]
	if !ok {
		return Provider{}, false
	}
	if p.KeyCheck != nil {
		k := *p.KeyCheck
		p.KeyCheck = &k
	}
	p.Tools = slices.Clone(p.Tools)
	for i := range p.Tools {
		p.Tools[i] = p.Tools[i].clone()
	}
	return p, true
}

// Tool returns copies of the provider and tool, or false if either ID is unknown.
func (c *Catalog) Tool(provider, id string) (Provider, Tool, bool) {
	for i, t := range c.providers[provider].Tools {
		if t.ID == id {
			p, _ := c.Provider(provider)
			return p, p.Tools[i], true
		}
	}
	return Provider{}, Tool{}, false
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func (t Tool) clone() Tool {
	t.Headers = maps.Clone(t.Headers)
	t.Fixed = maps.Clone(t.Fixed)
	if t.Example != nil {
		t.Example = cloneValue(t.Example).(map[string]any)
	}
	t.Params = cloneParams(t.Params)
	t.Pricing.Cost = cloneLines(t.Pricing.Cost)
	t.Pricing.Price = cloneLines(t.Pricing.Price)
	return t
}

func cloneParams(params []Param) []Param {
	if params == nil {
		return nil
	}
	out := make([]Param, len(params))
	for i, p := range params {
		p.Enum = slices.Clone(p.Enum)
		p.Min = clonePtr(p.Min)
		p.Max = clonePtr(p.Max)
		p.MaxLength = clonePtr(p.MaxLength)
		p.MinItems = clonePtr(p.MinItems)
		p.MaxItems = clonePtr(p.MaxItems)
		p.Default = cloneValue(p.Default)
		if p.Items != nil {
			p.Items = &cloneParams([]Param{*p.Items})[0]
		}
		p.Properties = cloneParams(p.Properties)
		out[i] = p
	}
	return out
}

// cloneValue deep-copies the maps and slices found in examples and defaults.
func cloneValue(v any) any {
	switch v := v.(type) {
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = cloneValue(x)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = cloneValue(x)
		}
		return out
	}
	return v
}

func cloneLines(lines []PriceLine) []PriceLine {
	out := slices.Clone(lines)
	for i := range out {
		l := &out[i]
		l.Units = clonePtr(l.Units)
		if l.When != nil {
			l.When = &When{Param: l.When.Param, In: slices.Clone(l.When.In)}
		}
	}
	return out
}
