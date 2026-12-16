package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	catalogdata "app/catalog"
	"app/internal/money"
)

func embedded(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load(catalogdata.Files)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCatalog(t *testing.T) {
	c := embedded(t)
	tools := c.Tools()
	if len(tools) != 3 || tools[0].ProviderID != "exa" || tools[1].ProviderID != "firecrawl" || tools[2].ProviderID != "tavily" {
		t.Fatal("unexpected catalog order")
	}
	if _, _, ok := c.Tool("exa", "other"); ok {
		t.Fatal("found missing tool")
	}
	p, tool, ok := c.Tool("exa", "search")
	if !ok {
		t.Fatal("missing exa")
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ToLower(string(data))
	if strings.Contains(s, `"cost"`) || strings.Contains(s, `"auth"`) || strings.Contains(s, "bearer") || !strings.Contains(s, `"price"`) {
		t.Fatal("unexpected pricing or auth visibility")
	}
	tools[0].Params[1].Enum[0] = "changed"
	tool.Pricing.Price[0].When.In[0] = "changed"
	*p.Tools[0].Params[2].Max = 0
	_, again, _ := c.Tool("exa", "search")
	if again.Params[1].Enum[0] != "auto" || again.Pricing.Price[0].When.In[0] != "auto" || *again.Params[2].Max != 25 {
		t.Fatal("catalog mutated")
	}
}

func parse(t *testing.T, tool Tool, raw string) Args {
	t.Helper()
	args, err := tool.ParseArgs([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return args
}

func response(provider string, n int) []byte {
	array := "[" + strings.TrimSuffix(strings.Repeat("{},", n), ",") + "]"
	if provider == "firecrawl" {
		return []byte(`{"data":{"web":` + array + "}}")
	}
	return []byte(`{"results":` + array + "}")
}

func TestCharges(t *testing.T) {
	c := embedded(t)
	for _, tc := range []struct {
		provider, extra string
		results         int
		max, actual     money.Micro
	}{
		{"exa", "", 10, 7000, 7000},
		{"exa", `,"numResults":25`, 12, 22000, 9000},
		{"exa", `,"numResults":25`, 3, 22000, 7000},
		{"exa", `,"type":"lite"`, 10, 4000, 4000},
		{"exa", `,"numResults":12`, 30, 9000, 9000},
		{"tavily", "", 0, 8000, 8000},
		{"tavily", `,"search_depth":"advanced"`, 0, 16000, 16000},
		{"firecrawl", `,"limit":10`, 10, 10000, 10000},
		{"firecrawl", `,"limit":11`, 11, 20000, 20000},
		{"firecrawl", `,"limit":25`, 11, 30000, 20000},
		{"firecrawl", `,"limit":25`, 0, 30000, 0},
	} {
		t.Run(fmt.Sprintf("%s%s/%d", tc.provider, tc.extra, tc.results), func(t *testing.T) {
			_, tool, _ := c.Tool(tc.provider, "search")
			args := parse(t, tool, `{"query":"q"`+tc.extra+"}")
			bodies := [][]byte{response(tc.provider, tc.results)}
			if tc.provider == "tavily" {
				bodies = [][]byte{nil, []byte("invalid")}
			}
			for _, lines := range [][]PriceLine{tool.Pricing.Price, tool.Pricing.Cost} {
				if got, err := MaxCharge(lines, args); err != nil || got != tc.max {
					t.Errorf("max = %d, %v, want %d", got, err, tc.max)
				}
				for _, body := range bodies {
					if got, err := ActualCharge(lines, args, body); err != nil || got != tc.actual {
						t.Errorf("actual = %d, %v, want %d", got, err, tc.actual)
					}
				}
			}
		})
	}
}

func TestActualBound(t *testing.T) {
	c := embedded(t)
	for _, id := range []string{"exa", "firecrawl"} {
		_, tool, _ := c.Tool(id, "search")
		lines := tool.Pricing.Price
		limit := tool.Params[len(tool.Params)-1]
		for n := *limit.Min; n <= *limit.Max; n++ {
			args := parse(t, tool, fmt.Sprintf(`{"query":"q","%s":%d}`, limit.Name, n))
			reserved, err := MaxCharge(lines, args)
			if err != nil {
				t.Fatal(err)
			}
			for count := 0; count <= 110; count++ {
				actual, err := ActualCharge(lines, args, response(id, count))
				if err != nil || actual < 0 || actual > reserved {
					t.Fatalf("%s n=%d count=%d: %d vs %d, %v", id, n, count, actual, reserved, err)
				}
			}
		}
	}
}

func TestUnpriceable(t *testing.T) {
	_, tool, _ := embedded(t).Tool("firecrawl", "search")
	args := parse(t, tool, `{"query":"q"}`)
	for _, raw := range []string{"", "{", "{}", `{"data":{}}`, `{"data":{"web":null}}`, `{"data":{"web":{}}}`, `{"data":{"web":[]}} {}`} {
		if _, err := ActualCharge(tool.Pricing.Price, args, []byte(raw)); !errors.Is(err, ErrUnpriceable) {
			t.Errorf("want ErrUnpriceable, got %v", err)
		}
	}
}
