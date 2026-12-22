package catalog

import "testing"

func TestProvidersReturnsOrderedCopies(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	providers := c.Providers()
	if len(providers) != len(c.providers) {
		t.Fatalf("got %d providers, want %d", len(providers), len(c.providers))
	}
	for i, provider := range providers {
		if i > 0 && providers[i-1].ID >= provider.ID {
			t.Fatalf("providers out of order at %q", provider.ID)
		}
		if provider.ID == "exa" {
			providers[i].Name = "Changed name"
			providers[i].Tools[0].ID = "changed-tool"
		}
	}
	exa, ok := c.Provider("exa")
	if !ok || exa.Name == "Changed name" || exa.Tools[0].ID == "changed-tool" {
		t.Fatal("changing the listed provider affected the catalog")
	}
}
