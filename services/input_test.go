package services_test

import (
	"encoding/json"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/internal/catalog"
	"app/internal/security"
	"app/services"
	"app/tests"
)

func TestScreenInputFollowsTheSetting(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, org := tests.VerifiedUser(t, client)
	_, other := tests.VerifiedUser(t, client)
	service := services.From(ctx).Security
	adapter := services.RelayScreener(service)
	args := []byte(`{"q":"ghp_` + strings.Repeat("a1B2c3D4e", 4) + `"}`)

	if got := adapter.ScreenInput(ctx, org, args); !got.Refuse || len(got.Findings) != 1 || got.Findings[0].Place != "/q" {
		t.Errorf("by default: got %+v, want it refused", got)
	}
	if err := service.SaveSettings(ctx, org, owner.ID, security.Settings{RemoveSecrets: true, WarnInjection: true}); err != nil {
		t.Fatal(err)
	}
	if got := adapter.ScreenInput(ctx, org, args); got.Refuse || !got.Finished || got.Findings != nil {
		t.Errorf("turned off: got %+v, want it through", got)
	}
	if got := adapter.ScreenInput(ctx, other, args); !got.Refuse {
		t.Errorf("another org: got %+v, want it refused", got)
	}

	// The query no longer finds its table. A harmless call doesn't need it.
	if _, err := db.Exec(ctx, "set local search_path = ''"); err != nil {
		t.Fatal(err)
	}
	if got := adapter.ScreenInput(ctx, org, []byte(`{"q":"a"}`)); got.Refuse || !got.Finished {
		t.Errorf("harmless: got %+v, want it through", got)
	}
	if got := adapter.ScreenInput(ctx, org, args); !got.Refuse {
		t.Errorf("unreadable setting: got %+v, want it refused", got)
	}
}

// Nobody could call a tool whose own example is refused.
func TestExamplesHoldNoSecrets(t *testing.T) {
	client := tests.New(t)
	svc := services.From(client.Context())
	matches := svc.Catalog.Search(catalog.Filter{})
	if len(matches) == 0 {
		t.Fatal("no tools")
	}
	for _, match := range matches {
		args, err := json.Marshal(match.Tool.Example)
		if err != nil {
			t.Fatal(err)
		}
		if got := svc.Security.CheckInput(t.Context(), args); !got.Finished || len(got.Findings) != 0 {
			t.Errorf("%s/%s: got %+v for its example", match.Provider.ID, match.Tool.ID, got)
		}
	}
}
