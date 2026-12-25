// Package tools shows the catalog of callable tools in the dashboard, by
// provider, with the keys the workspace saved for them.
package tools

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/handlers/orgs"
	"app/handlers/providers"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/money"
	"app/models"
	"app/policies"
	"app/services"
)

type listedTool struct {
	ID            string         `json:"id"`
	ProviderID    string         `json:"provider_id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Category      listedCategory `json:"category"`
	Currency      money.Currency `json:"currency"`
	FixedPrice    bool           `json:"fixed_price"`
	ExampleCharge money.Micro    `json:"example_charge_micro"`
}

type listedCategory struct {
	Value catalog.Category `json:"value"`
	Label string           `json:"label"`
}

type countedCategory struct {
	listedCategory
	Count int `json:"count"`
}

// Provider is what a page needs to show a provider and connect it.
type Provider struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Homepage   string `json:"homepage"`
	KeyHint    string `json:"key_hint,omitempty"`
	DataRegion string `json:"data_region"`
	// UsesAccount says people sign in to it on the Apps page instead of saving a
	// key. Connected is then about the person who looks at the page.
	UsesAccount bool `json:"uses_account"`
	// KeyState is empty when the workspace has no key for the provider.
	KeyState  accounts.ProviderKeyState `json:"key_state"`
	Connected bool                      `json:"connected"`
	// Checking says the provider's key check is probably still running, so the page polls.
	Checking bool `json:"checking"`
}

type filters struct {
	Query     string `json:"q"`
	Category  string `json:"category"`
	Connected bool   `json:"connected"`
	// EU keeps only tools of providers that process data in the EU.
	EU bool `json:"eu"`
	// Provider and Tool are what the panel shows. They don't narrow the list.
	Provider string `json:"provider"`
	Tool     string `json:"tool"`
}

type shownTool struct {
	listedTool
	TimeoutSeconds int                 `json:"timeout_seconds"`
	PriceLines     []catalog.PriceLine `json:"price_lines"`
	Params         []shownParam        `json:"params"`
	Example        map[string]any      `json:"example"`
	CallURL        string              `json:"call_url"`
}

// shownParam is one row of the parameter table. Nested parameters have their
// own row, named like place.city or urls[].
type shownParam struct {
	Name        string            `json:"name"`
	Type        catalog.ParamType `json:"type"`
	Description string            `json:"description"`
	Required    bool              `json:"required"`
	Default     any               `json:"default"`
	Enum        []string          `json:"enum"`
	Min         *int64            `json:"min"`
	Max         *int64            `json:"max"`
	MaxLength   *int              `json:"max_length"`
	MinItems    *int              `json:"min_items"`
	MaxItems    *int              `json:"max_items"`
}

// linkedWorkspace is the workspace a link was made for, when it isn't the current one.
type linkedWorkspace struct {
	// ID and Name are empty when the person isn't in that workspace.
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Index lists the tools, narrowed by the filters in the URL. A filter that
// doesn't fit, such as one in an old bookmark, is ignored.
func Index(r *web.Request) *web.Response {
	form, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	if !catalog.ValidQuery(form.Query) {
		form.Query = ""
	}
	if catalog.Category(form.Category).Label() == "" {
		form.Category = ""
	}
	orgID, _ := orgs.Current(r)
	keys, err := services.From(r).Accounts.ProviderKeys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	listed, err := ListProviders(r, keys)
	if err != nil {
		return web.Fail(err)
	}
	can, err := auth.Can(r, policies.ManageProviderKeys())
	if err != nil {
		return web.Fail(err)
	}

	// The counts ignore the chosen category, so people see what the others hold.
	filter := catalog.Filter{Query: form.Query}
	if form.EU {
		filter.Region = catalog.RegionEU
	}
	found := slices.DeleteFunc(services.From(r).Catalog.Search(filter), func(m catalog.Match) bool {
		return form.Connected && !listed[m.Provider.ID].Connected
	})
	tools := []listedTool{}
	for _, match := range found {
		if form.Category != "" && string(match.Tool.Category) != form.Category {
			continue
		}
		tool, err := list(match)
		if err != nil {
			return web.Fail(err)
		}
		tools = append(tools, tool)
	}

	if _, ok := listed[form.Provider]; !ok {
		form.Provider = ""
	}
	var opened *shownTool
	if match, ok := services.From(r).Catalog.Callable(form.Provider, form.Tool); !ok {
		form.Tool = ""
	} else if opened, err = describe(r, match); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tools", inertia.Props{
		// Null when no tool is open.
		"tool":       opened,
		"tools":      tools,
		"total":      len(found),
		"categories": countCategories(found),
		"providers":  listed,
		"keys":       providers.ListKeys(r, keys),
		"filters":    form,
		"can_manage": can,
	})
}

// Show describes one tool, with an example call to copy.
func Show(r *web.Request) *web.Response {
	match, ok := services.From(r).Catalog.Callable(r.PathValue("provider"), r.PathValue("tool"))
	if !ok {
		return web.Abort(http.StatusNotFound)
	}
	orgID, _ := orgs.Current(r)
	keys, err := services.From(r).Accounts.ProviderKeys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	listed, err := ListProviders(r, keys)
	if err != nil {
		return web.Fail(err)
	}
	can, err := auth.Can(r, policies.ManageProviderKeys())
	if err != nil {
		return web.Fail(err)
	}
	tool, err := describe(r, match)
	if err != nil {
		return web.Fail(err)
	}

	linked, err := otherWorkspace(r)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: tool.Name + " by " + match.Provider.Name})

	return inertia.Render("Tool", inertia.Props{
		"tool":             tool,
		"provider":         listed[match.Provider.ID],
		"can_manage":       can,
		"linked_workspace": linked,
	})
}

// otherWorkspace returns the workspace named in the link an agent gave the
// person, or nil when they are in it already. The page asks before switching: a
// key saved in the wrong workspace wouldn't help the agent.
func otherWorkspace(r *web.Request) (*linkedWorkspace, error) {
	id := r.URL.Query().Get("workspace")
	if current, _ := orgs.Current(r); id == "" || id == strconv.FormatInt(current, 10) {
		return nil, nil
	}
	rows, err := services.From(r).Accounts.Orgs(r, models.CurrentUser(r).ID)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if strconv.FormatInt(row.ID, 10) == id {
			return &linkedWorkspace{ID: row.ID, Name: row.Name}, nil
		}
	}

	return &linkedWorkspace{}, nil
}

func list(match catalog.Match) (listedTool, error) {
	charge, err := match.Tool.ExampleCharge()
	if err != nil {
		return listedTool{}, fmt.Errorf("price %s/%s: %w", match.Provider.ID, match.Tool.ID, err)
	}

	return listedTool{
		ID:            match.Tool.ID,
		ProviderID:    match.Provider.ID,
		Name:          match.Tool.Name,
		Description:   match.Tool.Description,
		Category:      listedCategory{Value: match.Tool.Category, Label: match.Tool.Category.Label()},
		Currency:      match.Tool.Pricing.Currency,
		FixedPrice:    match.Tool.Pricing.Fixed(),
		ExampleCharge: charge,
	}, nil
}

// describe adds what someone needs to call the tool.
func describe(r *web.Request, match catalog.Match) (*shownTool, error) {
	tool, err := list(match)
	if err != nil {
		return nil, err
	}
	callURL, err := api.URL(r, "api.tools.call", "provider", match.Provider.ID, "tool", match.Tool.ID)
	if err != nil {
		return nil, err
	}

	return &shownTool{
		listedTool:     tool,
		TimeoutSeconds: int(match.Tool.Timeout.Seconds()),
		PriceLines:     match.Tool.Pricing.Price,
		Params:         showParams("", match.Tool.Params),
		Example:        match.Tool.Example,
		CallURL:        callURL,
	}, nil
}

// ListProviders returns the providers with callable tools, by ID, with the
// state of the workspace's key or the person's account for each.
func ListProviders(r *web.Request, keys []accounts.ProviderKey) (map[string]Provider, error) {
	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	byProvider := make(map[string]accounts.ProviderKey, len(keys))
	for _, key := range keys {
		byProvider[key.ProviderID] = key
	}
	linked, err := svc.Accounts.LinkedAccounts(r, orgID)
	if err != nil {
		return nil, err
	}
	signedIn := map[string]bool{}
	for _, account := range linked {
		if account.UserID == models.CurrentUser(r).ID && account.State == accounts.LinkedAccountActive {
			signedIn[account.ProviderID] = true
		}
	}

	now := date.Now(r)
	listed := map[string]Provider{}
	for _, provider := range svc.Catalog.Providers() {
		if !provider.OwnKeyAllowed() {
			continue
		}
		key := byProvider[provider.ID]
		listed[provider.ID] = Provider{
			ID:          provider.ID,
			Name:        provider.Name,
			Homepage:    provider.Homepage,
			KeyHint:     provider.KeyHint,
			DataRegion:  string(provider.DataRegion),
			UsesAccount: provider.UsesAccount(),
			KeyState:    key.State,
			Connected:   key.State.Usable() || signedIn[provider.ID],
			Checking:    providers.Checking(provider, key, now),
		}
	}

	return listed, nil
}

// countCategories counts the tools of each category, largest first.
func countCategories(found []catalog.Match) []countedCategory {
	counts := make(map[catalog.Category]int)
	for _, match := range found {
		counts[match.Tool.Category]++
	}
	categories := make([]countedCategory, 0, len(counts))
	for category, count := range counts {
		categories = append(categories, countedCategory{listedCategory{category, category.Label()}, count})
	}
	slices.SortFunc(categories, func(a, b countedCategory) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
	})

	return categories
}

func showParams(prefix string, params []catalog.Param) []shownParam {
	rows := []shownParam{}
	for _, p := range params {
		rows = append(rows, showParam(prefix+p.Name, p)...)
	}

	return rows
}

func showParam(name string, p catalog.Param) []shownParam {
	rows := []shownParam{{
		Name: name, Type: p.Type, Description: p.Description, Required: p.Required, Default: p.Default, Enum: p.Enum,
		Min: p.Min, Max: p.Max, MaxLength: p.MaxLength, MinItems: p.MinItems, MaxItems: p.MaxItems,
	}}
	if p.Items != nil {
		rows = append(rows, showParam(name+"[]", *p.Items)...)
	}

	return append(rows, showParams(name+".", p.Properties)...)
}
