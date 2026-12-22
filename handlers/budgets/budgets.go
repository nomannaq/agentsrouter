// Package budgets shows the current org's spending on the billing page and
// changes its monthly limits.
package budgets

import (
	"errors"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/billing"
	"app/internal/money"
	"app/models"
	"app/policies"
	"app/services"
)

// listedBudget is this month's spending in one currency, by the workspace or by one key.
type listedBudget struct {
	// ID is 0 when no limit is set.
	ID int64 `json:"id"`
	// APIKeyID is 0 for the workspace.
	APIKeyID       int64          `json:"api_key_id"`
	KeyName        string         `json:"key_name"`
	KeyRevoked     bool           `json:"key_revoked"`
	Currency       money.Currency `json:"currency"`
	LimitMicro     *money.Micro   `json:"limit_micro"`
	RemainingMicro *money.Micro   `json:"remaining_micro"`
	ReservedMicro  money.Micro    `json:"reserved_micro"`
	SpentMicro     money.Micro    `json:"spent_micro"`
	ResetsAt       time.Time      `json:"resets_at"`
}

type keyOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type storeBudget struct {
	// APIKeyID is 0 for the workspace. A form without it is refused, so it
	// can't change the workspace's budget by accident.
	APIKeyID *int64 `json:"api_key_id"`
	Currency string `json:"currency"`
	Limit    string `json:"limit"`
}

func (f *storeBudget) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.APIKeyID, rule.Required, rule.Min(0)),
		rule.Field(&f.Currency, rule.Required, rule.In(string(money.USD), string(money.EUR))),
		rule.Field(&f.Limit, rule.Required, rule.Max(20)),
	)
}

func Index(r *web.Request) *web.Response {
	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	budgets, err := svc.Billing.Budgets(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	keys, err := svc.Accounts.Keys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	can, err := auth.Can(r, policies.ManageBudgets())
	if err != nil {
		return web.Fail(err)
	}

	options := make([]keyOption, 0, len(keys))
	for _, key := range keys {
		if key.RevokedAt == nil {
			options = append(options, keyOption{ID: key.ID, Name: key.Label()})
		}
	}

	return inertia.Render("Billing", inertia.Props{
		"budgets":    listBudgets(budgets, keys),
		"keys":       options,
		"can_manage": can,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageBudgets()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[storeBudget]()
	if err != nil {
		return web.Fail(err)
	}
	limit, err := money.ParseAmount(form.Limit)
	if err != nil {
		return web.Invalid("limit", "Enter an amount like 25 or 25.50, with at most two decimals.")
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Billing.SetBudget(r, orgID, models.CurrentUser(r).ID, *form.APIKeyID, money.Currency(form.Currency), limit)
	switch {
	case errors.Is(err, billing.ErrInvalidLimit):
		return web.Invalid("limit", "The highest budget is 1,000,000.00.")
	case errors.Is(err, billing.ErrKeyNotFound):
		return web.Invalid("api_key_id", "This API key no longer exists.")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Budget saved.")

	return web.RedirectRoute("billing")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageBudgets()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Billing.RemoveBudget(r, orgID, models.CurrentUser(r).ID, id)
	if errors.Is(err, billing.ErrBudgetNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Budget removed.")

	return web.RedirectRoute("billing")
}

func listBudgets(rows []billing.Budget, keys []accounts.Key) []listedBudget {
	byID := make(map[int64]accounts.Key, len(keys))
	for _, key := range keys {
		byID[key.ID] = key
	}

	listed := make([]listedBudget, 0, len(rows))
	for _, row := range rows {
		key := byID[row.APIKeyID]
		listed = append(listed, listedBudget{
			ID:             row.ID,
			APIKeyID:       row.APIKeyID,
			KeyName:        key.Label(),
			KeyRevoked:     key.RevokedAt != nil,
			Currency:       row.Currency,
			LimitMicro:     row.Limit,
			RemainingMicro: row.Remaining(),
			ReservedMicro:  row.Reserved,
			SpentMicro:     row.Spent,
			ResetsAt:       row.ResetsAt,
		})
	}

	return listed
}
