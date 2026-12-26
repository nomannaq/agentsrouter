// Package agents shows how to connect an agent such as Claude, and lists and
// disconnects the ones people connected by signing in: the connected apps of
// accounts. The authorizations package connects them.
package agents

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/keyrules"
	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/models"
	"app/policies"
	"app/services"
)

// listedAgent is one row of the connected agents table.
type listedAgent struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	// Host is where the agent is from. It can't be made up, unlike the name.
	Host       string     `json:"host"`
	OwnerName  *string    `json:"owner_name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at"`
	// Only holds the kinds of tools it may use. Empty means every tool: Inertia
	// sends nil as [], and a choice is never empty.
	Only []catalog.Category `json:"only"`
	// Sites holds the only sites it may send data to. Empty means every site, as above.
	Sites []string `json:"sites"`
}

func Index(r *web.Request) *web.Response {
	can, err := auth.Can(r, policies.ManageKeys())
	if err != nil {
		return web.Fail(err)
	}
	props, err := Props(r)
	if err != nil {
		return web.Fail(err)
	}
	props["can_manage"] = can
	props["categories"] = keyrules.Categories()

	return inertia.Render("Agents", props)
}

// Props is what a page needs to help someone connect an agent: the address to
// give it, and the agents connected so far. The last onboarding step uses it too.
func Props(r *web.Request) (inertia.Props, error) {
	orgID, _ := orgs.Current(r)
	rows, err := services.From(r).Accounts.Keys(r, orgID)
	if err != nil {
		return nil, err
	}
	mcpURL, err := api.URL(r, "api.mcp")
	if err != nil {
		return nil, err
	}

	return inertia.Props{"agents": list(rows), "mcp_url": mcpURL}, nil
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Accounts.RevokeKey(r, orgID, models.CurrentUser(r).ID, id)
	if errors.Is(err, accounts.ErrKeyNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Agent disconnected.")

	return web.RedirectRoute("agents")
}

// list returns the agents that are connected now. The audit log has the others.
func list(rows []accounts.Key) []listedAgent {
	agents := []listedAgent{}
	for _, row := range rows {
		if row.Kind != accounts.KindApp || row.RevokedAt != nil {
			continue
		}
		agents = append(agents, listedAgent{
			ID: row.ID, Name: row.Name, Host: host(row.ClientID), OwnerName: row.CreatedByName,
			CreatedAt: row.CreatedAt, LastUsedAt: row.LastUsedAt, Only: row.Only, Sites: row.Sites,
		})
	}

	return agents
}

func host(clientID *string) string {
	if clientID == nil {
		return ""
	}
	address, err := url.Parse(*clientID)
	if err != nil {
		return ""
	}

	return address.Host
}
