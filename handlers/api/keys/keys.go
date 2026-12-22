// Package keys answers /v1/key for a request that api.Key has authenticated.
package keys

import (
	"time"

	"go.laravel.com/web"

	"app/handlers/api"
	"app/internal/money"
	"app/services"
)

type keyJSON struct {
	KeyID   int64        `json:"key_id"`
	OrgID   int64        `json:"org_id"`
	Budgets []budgetJSON `json:"budgets"`
}

type budgetJSON struct {
	Scope          string         `json:"scope"`
	Currency       money.Currency `json:"currency"`
	LimitMicro     money.Micro    `json:"limit_micro"`
	RemainingMicro money.Micro    `json:"remaining_micro"`
	ResetsAt       time.Time      `json:"resets_at"`
}

// Show returns the org and key the request authenticated with, and the budgets
// that limit its calls.
func Show(r *web.Request) *web.Response {
	orgID, keyID := api.Current(r)
	budgets, err := services.From(r).Billing.KeyBudgets(r, orgID, keyID)
	if err != nil {
		return web.Fail(err)
	}

	key := keyJSON{KeyID: keyID, OrgID: orgID, Budgets: make([]budgetJSON, 0, len(budgets))}
	for _, budget := range budgets {
		scope := "workspace"
		if budget.APIKeyID != 0 {
			scope = "key"
		}
		key.Budgets = append(key.Budgets, budgetJSON{
			Scope: scope, Currency: budget.Currency, LimitMicro: *budget.Limit,
			RemainingMicro: *budget.Remaining(), ResetsAt: budget.ResetsAt,
		})
	}

	return web.JSON(key)
}
