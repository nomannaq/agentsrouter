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

//go:embed providers/*.yaml
var files embed.FS

// Load returns the read-only catalog of the providers built into the program.
func Load() (*Catalog, error) {
	providers, err := fs.Sub(files, "providers")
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
	return p, nil
}

func normalize(p *Provider) {
	for i := range p.Tools {
		p.Tools[i].ProviderID = p.ID
		// YAML uses native integers, while ParseArgs stores int64.
		for j := range p.Tools[i].Params {
			param := &p.Tools[i].Params[j]
			if n, ok := param.Default.(int); ok {
				param.Default = int64(n)
			}
		}
	}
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

// Tool returns copies of the provider and tool, or false if either ID is unknown.
func (c *Catalog) Tool(provider, id string) (Provider, Tool, bool) {
	p := c.providers[provider]
	for i, t := range p.Tools {
		if t.ID == id {
			p.Tools = slices.Clone(p.Tools)
			for j := range p.Tools {
				p.Tools[j] = p.Tools[j].clone()
			}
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
	// Validated examples and defaults contain only scalars.
	t.Example = maps.Clone(t.Example)
	t.Params = slices.Clone(t.Params)
	for i := range t.Params {
		p := &t.Params[i]
		p.Enum = slices.Clone(p.Enum)
		p.Min = clonePtr(p.Min)
		p.Max = clonePtr(p.Max)
		p.MaxLength = clonePtr(p.MaxLength)
	}
	t.Pricing.Cost = cloneLines(t.Pricing.Cost)
	t.Pricing.Price = cloneLines(t.Pricing.Price)
	return t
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
