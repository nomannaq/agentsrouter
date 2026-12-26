// Package keyrules limits which tools an API key or connected agent may use, and
// with which sites. The API keys and Agents tabs share it.
package keyrules

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/orgs"
	"app/internal/accounts"
	"app/internal/catalog"
	"app/models"
	"app/policies"
	"app/services"
)

// Every and Chosen are what a form sends: every tool, or those of the chosen
// categories. Saying which one it is keeps an empty choice from meaning all.
const (
	Every  = "every"
	Chosen = "chosen"
)

// Anywhere and Listed are the same for a list that someone types: no limit, or
// only what is in the list.
const (
	Anywhere = "anywhere"
	Listed   = "listed"
)

// NoneChosen tells someone why their choice wasn't saved.
const NoneChosen = "Choose at least one kind of tool."

type listedCategory struct {
	Value catalog.Category `json:"value"`
	Label string           `json:"label"`
}

type updateRules struct {
	Tools      string             `json:"tools"`
	Categories []catalog.Category `json:"categories"`
}

func (f *updateRules) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tools, rule.Required, rule.In(Every, Chosen)),
		rule.Field(&f.Categories, rule.Max(100)),
	)
}

type updateSites struct {
	Reach string `json:"reach"`
	Sites string `json:"sites"`
}

func (f *updateSites) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reach, rule.Required, rule.In(Anywhere, Listed)),
		rule.Field(&f.Sites, rule.Max(MaxTypedSites)),
	)
}

// MaxTypedSites is how many characters a list of sites may take in a form.
const MaxTypedSites = 10_000

// Typed turns a typed list into what accounts takes: nil for no limit.
func Typed(choice, typed string) []string {
	if choice != Listed {
		return nil
	}

	// Never nil, or an empty list would mean no limit.
	return append([]string{}, strings.FieldsFunc(typed, func(c rune) bool { return c == ',' || unicode.IsSpace(c) })...)
}

// InvalidSites tells someone why their list of sites wasn't saved.
func InvalidSites(err *accounts.SiteEntryError) *web.Response {
	switch {
	case err.Entry == "":
		return web.Invalid("sites", fmt.Sprintf("Enter 1 to %d sites.", accounts.MaxSites))
	case err.Shared:
		return web.Invalid("sites", fmt.Sprintf("Anyone can get a site under “%s”. Enter the one you trust, such as example.%s.", err.Entry, err.Entry))
	default:
		return web.Invalid("sites", fmt.Sprintf("“%s” isn't a site. Enter only its name, such as example.com, without https:// or a page.", err.Entry))
	}
}

// Categories lists the kinds of tools to choose from.
func Categories() []listedCategory {
	var listed []listedCategory
	for _, category := range catalog.Categories() {
		listed = append(listed, listedCategory{category, category.Label()})
	}

	return listed
}

// Only turns a form's choice into what accounts takes: nil for every tool.
func Only(tools string, categories []catalog.Category) []catalog.Category {
	if tools != Chosen {
		return nil
	}

	return append([]catalog.Category{}, categories...)
}

// Update changes which tools one key or connected agent may use.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateRules]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Accounts.LimitKey(r, orgID, models.CurrentUser(r).ID, id, Only(form.Tools, form.Categories))
	switch {
	case errors.Is(err, accounts.ErrKeyNotFound):
		return web.Abort(http.StatusNotFound)
	case errors.Is(err, accounts.ErrInvalidCategories):
		return web.Invalid("categories", NoneChosen)
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Saved.")

	return web.Back()
}

// UpdateSites changes the sites that one key or connected agent may send data to.
func UpdateSites(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageKeys()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[updateSites]()
	if err != nil {
		return web.Fail(err)
	}

	orgID, _ := orgs.Current(r)
	err = services.From(r).Accounts.LimitKeySites(r, orgID, models.CurrentUser(r).ID, id, Typed(form.Reach, form.Sites))
	if errors.Is(err, accounts.ErrKeyNotFound) {
		return web.Abort(http.StatusNotFound)
	}
	if invalid, ok := errors.AsType[*accounts.SiteEntryError](err); ok {
		return InvalidSites(invalid)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Saved.")

	return web.Back()
}
