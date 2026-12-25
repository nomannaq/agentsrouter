package home

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"

	"app/handlers/tools"
	"app/internal/accounts"
	"app/services"
)

const (
	// refusedFor is how long a key used from the wrong address stays on Home. The
	// Security page keeps it longer.
	refusedFor = 7 * 24 * time.Hour
	// nearlyUsed is the share of a budget, in percent, from which we warn: early
	// enough to raise it before calls are refused.
	nearlyUsed = 80
)

// warning is something that stops calls or may be an attack.
type warning struct {
	Text string `json:"text"`
	// Href is the page to fix it on, and Action what to do there.
	Href   string `json:"href"`
	Action string `json:"action"`
}

func warnings(
	ctx context.Context, orgID int64, canKeys bool,
	keys func() ([]accounts.Key, error), providers func() (map[string]tools.Provider, error),
) ([]warning, error) {
	found := []warning{}
	if canKeys { // The others don't see addresses, on Security either.
		refused, err := refusedKeys(ctx, orgID)
		if err != nil {
			return nil, err
		}
		found = append(found, refused...)
	}

	listed, err := providers()
	if err != nil {
		return nil, err
	}
	rejected := []warning{}
	for _, provider := range listed {
		if provider.KeyState == accounts.ProviderKeyInvalid {
			rejected = append(rejected, warning{provider.Name + " rejected the saved key, so calls to it fail.", "/tools", "Replace it"})
		}
	}
	slices.SortFunc(rejected, func(a, b warning) int { return strings.Compare(a.Text, b.Text) })
	found = append(found, rejected...)

	rows, err := keys()
	if err != nil {
		return nil, err
	}
	used, err := usedBudgets(ctx, orgID, rows)

	return append(found, used...), err
}

func refusedKeys(ctx context.Context, orgID int64) ([]warning, error) {
	uses, err := services.From(ctx).Accounts.RefusedKeyUses(ctx, orgID)
	if err != nil {
		return nil, err
	}
	since := date.Now(ctx).Add(-refusedFor)
	seen := map[int64]bool{}
	found := []warning{}
	for _, use := range uses {
		if use.Status != accounts.KeyStatusActive || seen[use.KeyID] || use.LastSeenAt.Before(since) {
			continue
		}
		seen[use.KeyID] = true
		found = append(found, warning{fmt.Sprintf("API key “%s” was used from an address it isn’t limited to.", use.KeyName), "/security", "Check it"})
	}

	return found, nil
}

func usedBudgets(ctx context.Context, orgID int64, keys []accounts.Key) ([]warning, error) {
	budgets, err := services.From(ctx).Billing.Budgets(ctx, orgID)
	if err != nil {
		return nil, err
	}
	// A key that doesn't work makes no calls, so its budget doesn't matter.
	owners := map[int64]string{0: "the workspace"}
	for _, key := range keys {
		if key.Status(date.Now(ctx)) == accounts.KeyStatusActive {
			owners[key.ID] = "“" + key.Label() + "”"
		}
	}

	found := []warning{}
	for _, budget := range budgets {
		owner, used := owners[budget.APIKeyID], budget.UsedPercent()
		if owner == "" || used < nearlyUsed {
			continue
		}
		text := fmt.Sprintf("The monthly %s budget of %s is %d%% used.", budget.Currency, owner, used)
		found = append(found, warning{text, "/billing", "See budgets"})
	}

	return found, nil
}
