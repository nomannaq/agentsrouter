package accounts

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"app/internal/catalog"
)

// MaxSites is how many sites one key's list may hold. The api_keys check has the
// same number.
const MaxSites = 50

// SiteEntryError means a list of sites can't be saved.
type SiteEntryError struct {
	// Entry is the one that can't be in the list. It is empty when the list has none, or more than MaxSites.
	Entry string
	// Shared says that anyone can get a name under Entry.
	Shared bool
}

func (e *SiteEntryError) Error() string {
	if e.Entry == "" {
		return fmt.Sprintf("the list needs 1 to %d sites", MaxSites)
	}
	return fmt.Sprintf("%q is not the name of one site", e.Entry)
}

// CheckSites returns a *catalog.SiteError when a call to a tool that could carry
// data out goes to a site that isn't on the key's list, or when that isn't clear.
func (r KeyRules) CheckSites(tool catalog.Tool, args catalog.Args) error {
	if r.Sites == nil || !tool.Exit {
		return nil
	}
	sites, err := tool.Sites(args)
	if err != nil {
		return err
	}
	for _, site := range sites {
		if !slices.ContainsFunc(r.Sites, func(allowed string) bool {
			return site == allowed || strings.HasSuffix(site, "."+allowed)
		}) {
			return &catalog.SiteError{Site: site}
		}
	}
	return nil
}

// LimitKeySites lets a key or connected app send data only to these sites and
// the ones under them, or to every site when sites is nil. The caller checks
// that the actor may manage keys.
func (s *Service) LimitKeySites(ctx context.Context, orgID, actorID, keyID int64, sites []string) error {
	stored, err := storedSites(sites)
	if err != nil {
		return fmt.Errorf("accounts: limit key sites: %w", err)
	}
	err = inOrg(ctx, orgID, func(ctx context.Context) error {
		before, err := changeList(ctx, `
			with before as (
				select id, allowed_sites from api_keys
				where id = ? and org_id = ? and revoked_at is null for update
			)
			update api_keys set allowed_sites = ? from before where api_keys.id = before.id
			returning before.allowed_sites as list`, keyID, orgID, stored)
		if err != nil {
			return err
		}
		return recordList(ctx, orgID, actorID, AuditKeySitesChanged, keyID, before, stored)
	})
	if err != nil {
		return fmt.Errorf("accounts: limit key sites: %w", err)
	}
	return nil
}

// storedSites checks a list and writes each site in its one spelling. Nil means
// every site, so an empty list is an error: it must never turn into that.
func storedSites(sites []string) ([]string, error) {
	if sites == nil {
		return nil, nil
	}
	if len(sites) == 0 || len(sites) > MaxSites {
		return nil, &SiteEntryError{}
	}
	stored := make([]string, len(sites))
	for i, entry := range sites {
		site, ok := catalog.ReadSite(entry)
		if !ok {
			return nil, &SiteEntryError{Entry: entry}
		}
		if catalog.SharedSite(site) {
			return nil, &SiteEntryError{Entry: entry, Shared: true}
		}
		stored[i] = site
	}
	slices.Sort(stored)
	return slices.Compact(stored), nil
}
