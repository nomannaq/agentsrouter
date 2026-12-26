package accounts

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/internal/catalog"
)

// KeyRules says which tools an API key or connected app may use, and where they
// may send data. Read them again for every request, because people change them.
type KeyRules struct {
	Kind KeyKind
	// Only holds the categories it may use. Nil means all of them.
	Only []catalog.Category
	// KeepsDataIn says that it may read someone's linked account, and that this
	// person didn't allow it to send data out as well.
	KeepsDataIn bool
	// Sites holds the only sites that a tool with Exit may go to. Nil means every site.
	Sites []string
}

// Check returns ErrCategoryNotAllowed or ErrSendingOutNotAllowed when the key
// may not use the tool.
func (r KeyRules) Check(tool catalog.Tool) error {
	if r.Only != nil && !slices.Contains(r.Only, tool.Category) {
		return ErrCategoryNotAllowed
	}
	if r.KeepsDataIn && tool.Exit {
		return ErrSendingOutNotAllowed
	}
	return nil
}

// KeyRules returns the rules of one of the org's keys. An account that needs a
// new sign-in counts too: its data may already be in the agent's context.
func (s *Service) KeyRules(ctx context.Context, orgID, keyID int64) (KeyRules, error) {
	var row struct {
		Kind        string   `db:"kind"`
		Only        []string `db:"tool_categories"`
		KeepsDataIn bool     `db:"keeps_data_in"`
		Sites       []string `db:"allowed_sites"`
	}
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		err := db.SelectOneInto(ctx, &row, `
			select kind, tool_categories, allowed_sites, exists (
				select from linked_account_keys
				where linked_account_keys.org_id = api_keys.org_id and api_key_id = api_keys.id and not may_send_out
			) as keeps_data_in
			from api_keys where org_id = ? and id = ?`, orgID, keyID)
		if db.IsNotFound(err) {
			return ErrKeyNotFound
		}
		return err
	})
	if err != nil {
		return KeyRules{}, fmt.Errorf("accounts: key rules: %w", err)
	}
	kind, err := ParseKeyKind(row.Kind)
	if err != nil {
		return KeyRules{}, err
	}
	return KeyRules{Kind: kind, Only: categories(row.Only), KeepsDataIn: row.KeepsDataIn, Sites: row.Sites}, nil
}

// LimitKey lets a key or connected app use only these categories, or every tool
// when only is nil. The caller checks that the actor may manage keys.
func (s *Service) LimitKey(ctx context.Context, orgID, actorID, keyID int64, only []catalog.Category) error {
	stored, err := storedCategories(only)
	if err != nil {
		return fmt.Errorf("accounts: limit key: %w", err)
	}
	err = inOrg(ctx, orgID, func(ctx context.Context) error {
		before, err := changeList(ctx, `
			with before as (
				select id, tool_categories from api_keys
				where id = ? and org_id = ? and revoked_at is null for update
			)
			update api_keys set tool_categories = ? from before where api_keys.id = before.id
			returning before.tool_categories as list`, keyID, orgID, stored)
		if err != nil {
			return err
		}
		return recordList(ctx, orgID, actorID, AuditKeyToolsChanged, keyID, before, stored)
	})
	if err != nil {
		return fmt.Errorf("accounts: limit key: %w", err)
	}
	return nil
}

// changeList runs an update of one key that returns the list it had before.
func changeList(ctx context.Context, query string, args ...any) ([]string, error) {
	var row struct {
		List []string `db:"list"`
	}
	err := db.SelectOneInto(ctx, &row, query, args...)
	if db.IsNotFound(err) {
		return nil, ErrKeyNotFound
	}
	return row.List, err
}

// storedCategories checks a choice of categories. Nil means every tool, so an
// empty choice is an error: it must never turn into all of them.
func storedCategories(only []catalog.Category) ([]string, error) {
	if only == nil {
		return nil, nil
	}
	if len(only) == 0 {
		return nil, ErrInvalidCategories
	}
	stored := make([]string, len(only))
	for i, category := range only {
		if category.Label() == "" {
			return nil, ErrInvalidCategories
		}
		stored[i] = string(category)
	}
	slices.Sort(stored)
	return slices.Compact(stored), nil
}

// categories keeps nil, which means all, apart from a choice. A category that
// the catalog no longer has matches no tool, so it needs no check here.
func categories(stored []string) []catalog.Category {
	if stored == nil {
		return nil
	}
	only := make([]catalog.Category, len(stored))
	for i, category := range stored {
		only[i] = catalog.Category(category)
	}
	return only
}
