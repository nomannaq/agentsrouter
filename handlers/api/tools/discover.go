package tools

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/money"
	"app/internal/relay"
	"app/services"
)

// Tool is one tool as agents see it in a list.
type Tool struct {
	Provider     string           `json:"provider"`
	ProviderName string           `json:"provider_name"`
	Tool         string           `json:"tool"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	Category     catalog.Category `json:"category"`
	DataRegion   catalog.Region   `json:"data_region"`
	Price        Price            `json:"price"`
	// Connected says a call with this API key works: the workspace has a provider
	// key, or the key may use an account that its owner signed in to.
	Connected bool `json:"connected"`
	// ConnectURL is where a person adds or connects it. It is set only while there is none.
	ConnectURL string `json:"connect_url,omitempty"`
}

// Price is what a call costs at most, for the tool's example.
type Price struct {
	Currency money.Currency `json:"currency"`
	// Fixed says every call costs the same. A fixed price of 0 is a free tool.
	Fixed           bool        `json:"fixed"`
	ExampleMaxMicro money.Micro `json:"example_max_micro"`
}

// Detail adds what an agent needs to call the tool.
type Detail struct {
	Tool
	PriceLines     []catalog.PriceLine `json:"price_lines"`
	TimeoutSeconds int                 `json:"timeout_seconds"`
	InputSchema    catalog.Schema      `json:"input_schema"`
	Example        map[string]any      `json:"example"`
	// AllowedSites is set when this API key may use the tool only with these sites
	// and the ones under them.
	AllowedSites []string `json:"allowed_sites,omitempty"`
}

// Index lists the tools that agents can call, best match first when searching.
func Index(r *web.Request) *web.Response {
	query, problem := parseQuery(r.URL.RawQuery)
	if problem != "" {
		return api.ErrorResponse(http.StatusUnprocessableEntity, "invalid_query", problem)
	}
	tools, err := Find(r, query.filter, query.connected)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"tools": tools})
}

// Show describes one tool: what it takes, what it costs and an example.
func Show(r *web.Request) *web.Response {
	tool, err := Describe(r, r.PathValue("provider"), r.PathValue("tool"))
	if err != nil {
		return callError(r, err)
	}

	return web.JSON(tool)
}

// Find returns the tools the current API key may use, best match first when
// searching. A nil connected takes tools with and without a provider key.
func Find(ctx context.Context, filter catalog.Filter, connected *bool) ([]Tool, error) {
	rules, err := keyRules(ctx)
	if err != nil {
		return nil, err
	}
	providers, err := connectedProviders(ctx)
	if err != nil {
		return nil, err
	}

	tools := []Tool{}
	for _, match := range services.From(ctx).Catalog.Search(filter) {
		if services.CheckTool(rules, match.Tool) != nil || connected != nil && providers[match.Provider.ID] != *connected {
			continue
		}
		tool, err := describe(ctx, match, providers[match.Provider.ID])
		if err != nil {
			return nil, err
		}
		tools = append(tools, tool)
	}

	return tools, nil
}

// Describe returns one tool, relay.ErrToolNotFound when nobody can call it, or
// relay.ErrToolNotAllowed when the current API key may not.
func Describe(ctx context.Context, provider, tool string) (Detail, error) {
	match, ok := services.From(ctx).Catalog.Callable(provider, tool)
	if !ok {
		return Detail{}, relay.ErrToolNotFound
	}
	rules, err := keyRules(ctx)
	if err != nil {
		return Detail{}, err
	}
	if err := services.CheckTool(rules, match.Tool); err != nil {
		return Detail{}, err
	}
	connected, err := connectedProviders(ctx)
	if err != nil {
		return Detail{}, err
	}
	described, err := describe(ctx, match, connected[match.Provider.ID])
	if err != nil {
		return Detail{}, err
	}

	var sites []string
	if match.Tool.Exit {
		sites = rules.Sites
	}

	return Detail{
		AllowedSites:   sites,
		Tool:           described,
		PriceLines:     match.Tool.Pricing.Price,
		TimeoutSeconds: int(match.Tool.Timeout.Seconds()),
		InputSchema:    match.Tool.InputSchema(),
		Example:        match.Tool.Example,
	}, nil
}

func describe(ctx context.Context, match catalog.Match, connected bool) (Tool, error) {
	charge, err := match.Tool.ExampleCharge()
	if err != nil {
		return Tool{}, fmt.Errorf("price %s/%s: %w", match.Provider.ID, match.Tool.ID, err)
	}
	tool := Tool{
		Provider:     match.Provider.ID,
		ProviderName: match.Provider.Name,
		Tool:         match.Tool.ID,
		Name:         match.Tool.Name,
		Description:  match.Tool.Description,
		Category:     match.Tool.Category,
		DataRegion:   match.Provider.DataRegion,
		Price: Price{
			Currency: match.Tool.Pricing.Currency, Fixed: match.Tool.Pricing.Fixed(), ExampleMaxMicro: charge,
		},
		Connected: connected,
	}
	if !connected {
		tool.ConnectURL = connectURL(ctx, match.Provider.ID, match.Tool.ID)
	}

	return tool, nil
}

// connectURL is the tool's page in the dashboard.
func connectURL(ctx context.Context, provider, tool string) string {
	return dashboardURL(ctx, "/tools/"+url.PathEscape(provider)+"/"+url.PathEscape(tool))
}

// dashboardURL is built from APP_URL and not from the request, whose host is the
// API's. It names the API key's workspace, because the person may be working in
// another one.
func dashboardURL(ctx context.Context, path string) string {
	orgID, _ := api.Current(ctx)

	return fmt.Sprintf("%s%s?workspace=%d", config.From(ctx).App.URL, path, orgID)
}

func keyRules(ctx context.Context) (accounts.KeyRules, error) {
	orgID, keyID := api.Current(ctx)

	return services.From(ctx).Accounts.KeyRules(ctx, orgID, keyID)
}

// connectedProviders says which providers the current API key can call.
func connectedProviders(ctx context.Context) (map[string]bool, error) {
	orgID, keyID := api.Current(ctx)
	svc := services.From(ctx).Accounts
	keys, err := svc.ProviderKeys(ctx, orgID)
	if err != nil {
		return nil, err
	}
	linked, err := svc.LinkedProviders(ctx, orgID, keyID)
	if err != nil {
		return nil, err
	}
	connected := make(map[string]bool, len(keys))
	for _, key := range keys {
		connected[key.ProviderID] = key.State.Usable()
	}
	for _, id := range linked {
		connected[id] = true
	}

	return connected, nil
}

type toolQuery struct {
	filter catalog.Filter
	// connected is nil when the agent didn't ask.
	connected *bool
}

// parseQuery refuses what it doesn't know, with a message for the agent. An agent
// that misspells a filter would otherwise take the whole list for its answer.
func parseQuery(raw string) (query toolQuery, problem string) {
	values, err := url.ParseQuery(raw)
	if err != nil {
		return toolQuery{}, "The query string is malformed."
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if len(values[name]) != 1 {
			return toolQuery{}, "Give each filter once."
		}
		value := values.Get(name)
		switch name {
		case "q":
			query.filter.Query = value
		case "category":
			query.filter.Category = catalog.Category(value)
			if value == "" {
				return toolQuery{}, unknownCategory()
			}
		case "data_region":
			query.filter.Region = catalog.Region(value)
			if value == "" {
				return toolQuery{}, unknownRegion()
			}
		case "provider":
			query.filter.ProviderID = value
		case "connected":
			if value != "true" && value != "false" {
				return toolQuery{}, "connected must be true or false."
			}
			query.connected = new(value == "true")
		default:
			return toolQuery{}, "Unknown filter. Use q, category, data_region, provider or connected."
		}
	}

	return query, FilterProblem(query.filter, "q")
}

// FilterProblem says what is wrong with a filter from outside, or nothing.
// searchField is what the caller calls the search text.
func FilterProblem(filter catalog.Filter, searchField string) string {
	switch {
	case !catalog.ValidQuery(filter.Query):
		return fmt.Sprintf("%s must be valid UTF-8 of at most %d characters.", searchField, catalog.MaxQuery)
	case filter.Category != "" && filter.Category.Label() == "":
		return unknownCategory()
	case filter.Region != "" && !slices.Contains(catalog.Regions(), filter.Region):
		return unknownRegion()
	default:
		return ""
	}
}

func unknownCategory() string { return "Unknown category. Use " + oneOf(catalog.Categories()) + "." }

func unknownRegion() string { return "Unknown data_region. Use " + oneOf(catalog.Regions()) + "." }

// oneOf names the allowed values, so an agent can correct itself.
func oneOf[T ~string](values []T) string {
	names := make([]string, len(values))
	for i, value := range values {
		names[i] = string(value)
	}
	last := len(names) - 1

	return strings.Join(names[:last], ", ") + " or " + names[last]
}
