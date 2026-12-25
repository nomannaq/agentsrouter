// Package security shows what may be going wrong in the current org.
package security

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/policies"
	"app/services"
)

// refusedUse is a network from which a key was refused.
type refusedUse struct {
	KeyID       int64              `json:"key_id"`
	KeyName     string             `json:"key_name"`
	Status      accounts.KeyStatus `json:"status"`
	Network     string             `json:"network"`
	FirstSeenAt time.Time          `json:"first_seen_at"`
	LastSeenAt  time.Time          `json:"last_seen_at"`
}

// Index shows the refused uses only to people who can delete a key.
func Index(r *web.Request) *web.Response {
	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	if !can {
		return inertia.Render("Security", inertia.Props{"can_manage": false, "refused": []refusedUse{}})
	}

	orgID, _ := orgs.Current(r)
	uses, err := services.From(r).Accounts.RefusedKeyUses(r, orgID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Security", inertia.Props{"can_manage": true, "refused": listUses(uses)})
}

func listUses(uses []accounts.RefusedKeyUse) []refusedUse {
	listed := make([]refusedUse, 0, len(uses))
	for _, use := range uses {
		listed = append(listed, refusedUse(use))
	}

	return listed
}
