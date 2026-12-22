package tools

import (
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/internal/catalog"
	"app/internal/money"
	"app/services"
)

type toolJSON struct {
	Provider     string           `json:"provider"`
	ProviderName string           `json:"provider_name"`
	Tool         string           `json:"tool"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	Category     catalog.Category `json:"category"`
	DataRegion   catalog.Region   `json:"data_region"`
	Price        priceJSON        `json:"price"`
	// Connected says the workspace has a provider key that calls can use.
	Connected bool `json:"connected"`
	// ConnectURL is where a person adds that key. It is set only while there is none.
	ConnectURL string `json:"connect_url,omitempty"`
}

type priceJSON struct {
	Currency money.Currency `json:"currency"`
	// Fixed says every call costs the same.
	Fixed           bool        `json:"fixed"`
	ExampleMaxMicro money.Micro `json:"example_max_micro"`
}

type toolDetailJSON struct {
	toolJSON
	PriceLines     []catalog.PriceLine `json:"price_lines"`
	TimeoutSeconds int                 `json:"timeout_seconds"`
	InputSchema    catalog.Schema      `json:"input_schema"`
	Example        map[string]any      `json:"example"`
}

// Index lists the tools that agents can call, best match first when searching.
func Index(r *web.Request) *web.Response {
	query, problem := parseQuery(r.URL.RawQuery)
	if problem != "" {
		return api.ErrorResponse(http.StatusUnprocessableEntity, "invalid_query", problem)
	}
	connected, err := connectedProviders(r)
	if err != nil {
		return web.Fail(err)
	}

	tools := []toolJSON{}
	for _, match := range services.From(r).Catalog.Search(query.filter) {
		if query.connected != nil && connected[match.Provider.ID] != *query.connected {
			continue
		}
		tool, err := describe(r, match, connected[match.Provider.ID])
		if err != nil {
			return web.Fail(err)
		}
		tools = append(tools, tool)
	}

	return web.JSON(map[string]any{"tools": tools})
}

// Show describes one tool: what it takes, what it costs and an example.
func Show(r *web.Request) *web.Response {
	match, ok := services.From(r).Catalog.Callable(r.PathValue("provider"), r.PathValue("tool"))
	if !ok {
		return toolNotFound()
	}
	connected, err := connectedProviders(r)
	if err != nil {
		return web.Fail(err)
	}
	tool, err := describe(r, match, connected[match.Provider.ID])
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(toolDetailJSON{
		toolJSON:       tool,
		PriceLines:     match.Tool.Pricing.Price,
		TimeoutSeconds: int(match.Tool.Timeout.Seconds()),
		InputSchema:    match.Tool.InputSchema(),
		Example:        match.Tool.Example,
	})
}

func describe(r *web.Request, match catalog.Match, connected bool) (toolJSON, error) {
	charge, err := match.Tool.ExampleCharge()
	if err != nil {
		return toolJSON{}, fmt.Errorf("price %s/%s: %w", match.Provider.ID, match.Tool.ID, err)
	}
	tool := toolJSON{
		Provider:     match.Provider.ID,
		ProviderName: match.Provider.Name,
		Tool:         match.Tool.ID,
		Name:         match.Tool.Name,
		Description:  match.Tool.Description,
		Category:     match.Tool.Category,
		DataRegion:   match.Provider.DataRegion,
		Price: priceJSON{
			Currency: match.Tool.Pricing.Currency, Fixed: match.Tool.Pricing.Fixed(), ExampleMaxMicro: charge,
		},
		Connected: connected,
	}
	if !connected {
		tool.ConnectURL = connectURL(r, match.Provider.ID, match.Tool.ID)
	}

	return tool, nil
}

// connectURL is the tool's page in the dashboard. It is built from APP_URL and
// not from the request, whose host is the API's. It names the API key's
// workspace, because the person may be working in another one.
func connectURL(r *web.Request, provider, tool string) string {
	orgID, _ := api.Current(r)

	return fmt.Sprintf("%s/tools/%s/%s?workspace=%d", config.From(r).App.URL, url.PathEscape(provider), url.PathEscape(tool), orgID)
}

func connectedProviders(r *web.Request) (map[string]bool, error) {
	orgID, _ := api.Current(r)
	keys, err := services.From(r).Accounts.ProviderKeys(r, orgID)
	if err != nil {
		return nil, err
	}
	connected := make(map[string]bool, len(keys))
	for _, key := range keys {
		connected[key.ProviderID] = key.State.Usable()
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
			if !catalog.ValidQuery(value) {
				return toolQuery{}, fmt.Sprintf("q must be valid UTF-8 of at most %d characters.", catalog.MaxQuery)
			}
			query.filter.Query = value
		case "category":
			query.filter.Category = catalog.Category(value)
			if query.filter.Category.Label() == "" {
				return toolQuery{}, "Unknown category. Use " + oneOf(catalog.Categories()) + "."
			}
		case "data_region":
			query.filter.Region = catalog.Region(value)
			if !slices.Contains(catalog.Regions(), query.filter.Region) {
				return toolQuery{}, "Unknown data_region. Use " + oneOf(catalog.Regions()) + "."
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

	return query, ""
}

// oneOf names the allowed values, so an agent can correct itself.
func oneOf[T ~string](values []T) string {
	names := make([]string, len(values))
	for i, value := range values {
		names[i] = string(value)
	}
	last := len(names) - 1

	return strings.Join(names[:last], ", ") + " or " + names[last]
}
