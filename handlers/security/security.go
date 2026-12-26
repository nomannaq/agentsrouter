// Package security shows what may be going wrong in the current org.
package security

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/relay"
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

// finding is something found in the input or the result of a call.
type finding struct {
	CallID    int64     `json:"call_id"`
	CreatedAt time.Time `json:"created_at"`
	// KeyName is empty for a key whose row is gone.
	KeyName      string `json:"key_name"`
	ProviderName string `json:"provider_name"`
	ToolName     string `json:"tool_name"`
	Rule         string `json:"rule"`
	// Place is where in the input or the result, and empty when that isn't JSON.
	Place string `json:"place"`
	// Removed says that the call was refused when InInput is true.
	Removed bool `json:"removed"`
	InInput bool `json:"in_input"`
}

// Index shows flagged results to everyone, as Activity does, and its other lists
// only to people who can delete a key.
func Index(r *web.Request) *web.Response {
	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	keys, err := svc.Accounts.Keys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	flagged, err := svc.Relay.Flagged(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	checks, err := svc.Security.Settings(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{
		"can_manage": can, "has_detector": svc.Security.HasDetector(), "warn_injection": checks.WarnInjection, "flagged": listFindings(flagged, keys, svc.Catalog), "refused": []refusedUse{}, "findings": []finding{},
	}
	if !can {
		return inertia.Render("Security", props)
	}

	uses, err := svc.Accounts.RefusedKeyUses(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	found, err := svc.Relay.Findings(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	props["refused"], props["findings"] = listUses(uses), listFindings(found, keys, svc.Catalog)

	return inertia.Render("Security", props)
}

func listUses(uses []accounts.RefusedKeyUse) []refusedUse {
	listed := make([]refusedUse, 0, len(uses))
	for _, use := range uses {
		listed = append(listed, refusedUse(use))
	}

	return listed
}

// listFindings falls back to IDs for a tool that has left the catalog.
func listFindings(found []relay.RecordedFinding, keys []accounts.Key, tools *catalog.Catalog) []finding {
	names := make(map[int64]string, len(keys))
	for _, key := range keys {
		names[key.ID] = key.Label()
	}
	listed := make([]finding, 0, len(found))
	for _, f := range found {
		row := finding{
			CallID: f.CallID, CreatedAt: f.CreatedAt, ProviderName: f.ProviderID, ToolName: f.ToolID,
			Rule: f.Rule, Place: f.Place, Removed: f.Removed, InInput: f.InInput,
		}
		if f.APIKeyID != nil {
			row.KeyName = names[*f.APIKeyID]
		}
		if provider, tool, ok := tools.Tool(f.ProviderID, f.ToolID); ok {
			row.ProviderName, row.ToolName = provider.Name, tool.Name
		}
		listed = append(listed, row)
	}

	return listed
}
