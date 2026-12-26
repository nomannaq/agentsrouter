// Package audit lists the current org's audit log.
package audit

import (
	"cmp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/money"
	"app/policies"
	"app/services"
)

type listedEvent struct {
	ID          int64   `json:"id"`
	Action      string  `json:"action"`
	ActorName   *string `json:"actor_name"`
	TargetLabel *string `json:"target_label"`
	Role        *string `json:"role"`
	// OwnerName is whose linked account it was, when not the actor's own.
	OwnerName *string `json:"owner_name"`
	// Budget is set for budget changes only.
	Budget *listedBudgetChange `json:"budget"`
	// List is set when a key's tools, addresses or sites changed, but not for older events.
	List      *listedChange `json:"list"`
	CreatedAt time.Time     `json:"created_at"`
}

// listedChange is a key's limit before and after a change. Empty means no limit:
// Inertia sends nil as [], and a list is never empty.
type listedChange struct {
	Before []string `json:"before"`
	After  []string `json:"after"`
}

// listedBudgetChange is a limit before and after a change. Null means no limit.
type listedBudgetChange struct {
	// APIKeyID is 0 for the workspace's budget.
	APIKeyID      int64          `json:"api_key_id"`
	Currency      money.Currency `json:"currency"`
	OldLimitMicro *money.Micro   `json:"old_limit_micro"`
	NewLimitMicro *money.Micro   `json:"new_limit_micro"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ViewAudit()); err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	rows, err := svc.Accounts.AuditEvents(r, orgID)
	if err != nil {
		return web.Fail(err)
	}

	for i, row := range rows {
		aboutProvider := strings.HasPrefix(string(row.Action), "provider_key.") || strings.HasPrefix(string(row.Action), "account.")
		if row.TargetLabel == nil || !aboutProvider {
			continue
		}
		if provider, ok := svc.Catalog.Provider(*row.TargetLabel); ok {
			rows[i].TargetLabel = &provider.Name
		}
	}

	return inertia.Render("Audit", inertia.Props{"events": listEvents(rows)})
}

func listEvents(rows []accounts.AuditEvent) []listedEvent {
	listed := make([]listedEvent, 0, len(rows))
	for _, row := range rows {
		var role *string
		if row.Role != nil {
			value := string(*row.Role)
			role = &value
		}
		var budget *listedBudgetChange
		if change := row.Budget; change != nil {
			budget = &listedBudgetChange{
				APIKeyID: change.APIKeyID, Currency: change.Currency,
				OldLimitMicro: change.OldLimit, NewLimitMicro: change.NewLimit,
			}
		}
		listed = append(listed, listedEvent{
			ID:          row.ID,
			Action:      string(row.Action),
			ActorName:   row.ActorName,
			TargetLabel: row.TargetLabel,
			Role:        role,
			OwnerName:   row.OwnerName,
			Budget:      budget,
			List:        listChange(row),
			CreatedAt:   row.CreatedAt,
		})
	}

	return listed
}

// listChange names tools the way people chose them.
func listChange(row accounts.AuditEvent) *listedChange {
	if row.List == nil {
		return nil
	}
	if row.Action != accounts.AuditKeyToolsChanged {
		return &listedChange{Before: row.List.Before, After: row.List.After}
	}

	return &listedChange{Before: labels(row.List.Before), After: labels(row.List.After)}
}

// labels keeps the name of a category that the catalog no longer has.
func labels(categories []string) []string {
	named := make([]string, len(categories))
	for i, category := range categories {
		named[i] = cmp.Or(catalog.Category(category).Label(), category)
	}

	return named
}
