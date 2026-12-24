// Package activity shows the calls that the current org's keys and apps made.
package activity

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/internal/money"
	"app/internal/relay"
	"app/services"
)

const perPage = 50

// ranges are the time ranges to choose from.
var ranges = map[string]time.Duration{
	"24h": 24 * time.Hour,
	"7d":  7 * 24 * time.Hour,
	"30d": 30 * 24 * time.Hour,
}

// filters come from the URL. One that doesn't fit, such as one in an old
// bookmark, is ignored.
type filters struct {
	Range  string `json:"range"`
	Failed bool   `json:"failed"`
	// Key is an API key or a connected agent.
	Key      int64  `json:"key"`
	Provider string `json:"provider"`
	// Call opens one call. It doesn't narrow the list.
	Call int64 `json:"call"`
}

// option is something to filter by.
type option[T any] struct {
	ID   T      `json:"id"`
	Name string `json:"name"`
}

// Call is one row of a list of calls.
type Call struct {
	ID        int64     `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	// KeyName is empty for a key that was deleted.
	KeyName      string `json:"key_name"`
	ProviderID   string `json:"provider_id"`
	ProviderName string `json:"provider_name"`
	ToolName     string `json:"tool_name"`
	Succeeded    bool   `json:"succeeded"`
	Outcome      string `json:"outcome"`
	// Status is null when the provider never answered.
	Status       *int           `json:"status"`
	DurationMS   int64          `json:"duration_ms"`
	Currency     money.Currency `json:"currency"`
	MaximumMicro money.Micro    `json:"maximum_micro"`
	// ActualMicro is null when the answer didn't say what the call cost.
	ActualMicro *money.Micro `json:"actual_micro"`
	// CountedMicro is null for old calls whose price wasn't known.
	CountedMicro *money.Micro `json:"counted_micro"`
}

type shownCall struct {
	Call
	// ToolURL is empty when the tool is no longer offered.
	ToolURL    string              `json:"tool_url"`
	PriceLines []catalog.PriceLine `json:"price_lines"`
}

// Totals adds up the calls priced in one currency.
type Totals struct {
	Currency     money.Currency `json:"currency"`
	Calls        int64          `json:"calls"`
	Failed       int64          `json:"failed"`
	CountedMicro money.Micro    `json:"counted_micro"`
}

// Index lists the calls, newest first. All members may see it.
func Index(r *web.Request) *web.Response {
	orgID, _ := orgs.Current(r)
	svc := services.From(r)
	form, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	if ranges[form.Range] == 0 {
		form.Range = "7d"
	}
	keys, err := svc.Accounts.Keys(r, orgID)
	if err != nil {
		return web.Fail(err)
	}
	names := newLookup(keys, svc.Catalog)
	if names.keys[form.Key] == "" {
		form.Key = 0
	}
	if !names.providers[form.Provider].OwnKeyAllowed() { // not one of the choices
		form.Provider = ""
	}
	filter := relay.CallFilter{
		Since:    date.Now(r).Add(-ranges[form.Range]),
		APIKeyID: form.Key, ProviderID: form.Provider, FailedOnly: form.Failed,
	}

	return inertia.Render("Activity", inertia.Props{
		"calls": func(ctx context.Context) (*pagination.CursorPaginator[Call], error) {
			calls, err := svc.Relay.Calls(ctx, orgID, filter, r.Page(perPage))
			if err != nil {
				return nil, err
			}

			return calls.Map(names.call), nil
		},
		"totals": func(ctx context.Context) ([]Totals, error) {
			totals, err := svc.Relay.CallTotals(ctx, orgID, filter)

			return listTotals(totals), err
		},
		"call": func(ctx context.Context) (*shownCall, error) {
			return show(ctx, svc, orgID, form.Call, names)
		},
		"filters":   form,
		"keys":      keyOptions(keys),
		"providers": providerOptions(names.providers),
	})
}

// Latest returns the org's newest calls. keys are the org's, to name them.
func Latest(ctx context.Context, orgID int64, keys []accounts.Key, count int) ([]Call, error) {
	svc := services.From(ctx)
	calls, err := svc.Relay.Calls(ctx, orgID, relay.CallFilter{}, pagination.Page{Size: count})
	if err != nil {
		return nil, err
	}
	names := newLookup(keys, svc.Catalog)
	latest := make([]Call, 0, count)
	for _, call := range calls.Items() {
		latest = append(latest, names.call(call))
	}

	return latest, nil
}

// Since adds up the org's calls from start until now.
func Since(ctx context.Context, orgID int64, start time.Time) ([]Totals, error) {
	totals, err := services.From(ctx).Relay.CallTotals(ctx, orgID, relay.CallFilter{Since: start})

	return listTotals(totals), err
}

// show returns nil without an ID, or when the org has no such call.
func show(ctx context.Context, svc *services.Services, orgID, id int64, names lookup) (*shownCall, error) {
	if id == 0 {
		return nil, nil
	}
	call, lines, err := svc.Relay.Call(ctx, orgID, id)
	if errors.Is(err, relay.ErrCallNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	shown := &shownCall{Call: names.call(call), PriceLines: lines}
	if _, ok := svc.Catalog.Callable(call.ProviderID, call.ToolID); ok {
		shown.ToolURL = "/tools/" + call.ProviderID + "/" + call.ToolID
	}

	return shown, nil
}

// lookup holds what calls refer to by ID.
type lookup struct {
	keys      map[int64]string
	providers map[string]catalog.Provider
}

func newLookup(keys []accounts.Key, tools *catalog.Catalog) lookup {
	l := lookup{keys: make(map[int64]string, len(keys)), providers: map[string]catalog.Provider{}}
	for _, key := range keys {
		l.keys[key.ID] = key.Label()
	}
	for _, provider := range tools.Providers() {
		l.providers[provider.ID] = provider
	}

	return l
}

// call falls back to IDs for a tool that has left the catalog.
func (l lookup) call(call relay.RecordedCall) Call {
	listed := Call{
		ID: call.ID, CreatedAt: call.CreatedAt,
		ProviderID: call.ProviderID, ProviderName: call.ProviderID, ToolName: call.ToolID,
		Succeeded: call.Succeeded(), Outcome: string(call.Outcome), Status: call.Status, DurationMS: call.DurationMS,
		Currency: call.Currency, MaximumMicro: call.Maximum, ActualMicro: call.Actual, CountedMicro: call.Counted,
	}
	if call.APIKeyID != nil {
		listed.KeyName = l.keys[*call.APIKeyID]
	}
	provider, ok := l.providers[call.ProviderID]
	if !ok {
		return listed
	}
	listed.ProviderName = provider.Name
	for _, tool := range provider.Tools {
		if tool.ID == call.ToolID {
			listed.ToolName = tool.Name
		}
	}

	return listed
}

func listTotals(totals []relay.CallTotals) []Totals {
	listed := make([]Totals, 0, len(totals))
	for _, t := range totals {
		listed = append(listed, Totals{Currency: t.Currency, Calls: t.Calls, Failed: t.Failed, CountedMicro: t.Counted})
	}

	return listed
}

// keyOptions keeps revoked keys, because their calls are still listed.
func keyOptions(keys []accounts.Key) []option[int64] {
	options := make([]option[int64], 0, len(keys))
	for _, key := range keys {
		name := key.Label()
		if key.RevokedAt != nil {
			name += revokedSuffix(key.Kind)
		}
		options = append(options, option[int64]{ID: key.ID, Name: name})
	}

	return options
}

func revokedSuffix(kind accounts.KeyKind) string {
	if kind == accounts.KindApp {
		return ", disconnected"
	}

	return ", revoked"
}

// providerOptions lists the providers whose tools can be called.
func providerOptions(providers map[string]catalog.Provider) []option[string] {
	options := []option[string]{}
	for _, provider := range providers {
		if provider.OwnKeyAllowed() {
			options = append(options, option[string]{ID: provider.ID, Name: provider.Name})
		}
	}
	slices.SortFunc(options, func(a, b option[string]) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})

	return options
}
