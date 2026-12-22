package relay_test

import (
	"io"
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/internal/catalog"
	"app/tests"
)

func TestCallStoresStablePriceLineJSON(t *testing.T) {
	client, req, cred := fixture(t)
	ctx := client.Context()
	p := provider()
	p.Tools[0].Pricing.Price[0].When = &catalog.When{Param: "name", In: []string{"test item"}}
	svc, _ := server(t, p, cred, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	got, err := svc.Forward(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	tests.InOrg(t, ctx, req.OrgID)
	const want = `[{"name":"results","amount_micro":10,"when":{"param":"name","in":["test item"]},"units":{"param":"limit","response":"results","free":0,"per":1}}]`
	matches, err := db.SelectOne[bool](ctx, "select price_lines = ?::jsonb from calls where id = ?", want, got.CallID)
	if err != nil || !matches {
		t.Fatalf("stored price_lines must equal %s, matches = %v, err = %v", want, matches, err)
	}
}
