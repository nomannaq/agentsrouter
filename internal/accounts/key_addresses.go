package accounts

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"

	"go.laravel.com/db"
)

// MaxAddresses is how many addresses and ranges one key's list may hold. The
// api_keys check has the same number.
const MaxAddresses = 20

// WidestIPv4 and WidestIPv6 are the shortest prefixes a range may have. Anything
// wider is hardly a limit, and most likely a typo.
const (
	WidestIPv4 = 8
	WidestIPv6 = 32
)

// AddressError means a list of addresses can't be saved.
type AddressError struct {
	// Entry is the one that can't be in the list. It is empty when the list has none, or more than MaxAddresses.
	Entry string
}

func (e *AddressError) Error() string {
	if e.Entry == "" {
		return fmt.Sprintf("the list needs 1 to %d addresses", MaxAddresses)
	}
	return fmt.Sprintf("%q is not a public address or range, or is too wide", e.Entry)
}

// LimitKeyAddresses lets an API key be used only from these addresses and
// ranges, or from anywhere when addresses is nil. A connected app is
// ErrKeyNotFound: everyone's Claude or ChatGPT calls from the same addresses.
// The caller checks that the actor may manage keys.
func (s *Service) LimitKeyAddresses(ctx context.Context, orgID, actorID, keyID int64, addresses []string) error {
	stored, err := storedAddresses(addresses)
	if err != nil {
		return fmt.Errorf("accounts: limit key addresses: %w", err)
	}
	err = inOrg(ctx, orgID, func(ctx context.Context) error {
		before, err := changeList(ctx, `
			with before as (
				select id, allowed_addresses from api_keys
				where id = ? and org_id = ? and kind = 'key' and revoked_at is null for update
			)
			update api_keys set allowed_addresses = ? from before where api_keys.id = before.id
			returning before.allowed_addresses as list`, keyID, orgID, stored)
		if err != nil {
			return err
		}
		if err := forgetAllowed(ctx, orgID, keyID, stored); err != nil {
			return err
		}
		return recordList(ctx, orgID, actorID, AuditKeyAddressesChanged, keyID, before, stored)
	})
	if err != nil {
		return fmt.Errorf("accounts: limit key addresses: %w", err)
	}
	return nil
}

// checkAddress returns ErrAddressNotAllowed when the key may not be used from ip.
func checkAddress(ctx context.Context, keyID int64, ip string) error {
	var row struct {
		Allowed []string `db:"allowed_addresses"`
	}
	err := db.SelectOneInto(ctx, &row, "select allowed_addresses from api_keys where id = ?", keyID)
	if db.IsNotFound(err) {
		return ErrInvalidKey // Deleted since the lookup.
	}
	if err != nil {
		return err
	}
	return allowedFrom(row.Allowed, ip)
}

// allowedFrom checks ip against a stored list. A nil list allows every address.
// Whatever can't be read allows none.
func allowedFrom(stored []string, ip string) error {
	if stored == nil {
		return nil
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ErrAddressNotAllowed
	}
	addr = addr.Unmap()
	for _, entry := range stored {
		prefix, err := parseAddress(entry)
		if err != nil {
			return err
		}
		if prefix.Contains(addr) {
			return nil
		}
	}
	return ErrAddressNotAllowed
}

// storedAddresses checks a list and writes each entry in its standard form. Nil
// means anywhere, so an empty list is an error: it must never turn into that.
func storedAddresses(addresses []string) ([]string, error) {
	if addresses == nil {
		return nil, nil
	}
	if len(addresses) == 0 || len(addresses) > MaxAddresses {
		return nil, &AddressError{}
	}
	stored := make([]string, len(addresses))
	for i, entry := range addresses {
		prefix, err := parseAddress(entry)
		if err != nil {
			return nil, err
		}
		if !limits(prefix) {
			return nil, &AddressError{Entry: entry}
		}
		stored[i] = prefix.String()
		if prefix.IsSingleIP() {
			stored[i] = prefix.Addr().String()
		}
	}
	slices.Sort(stored)
	return slices.Compact(stored), nil
}

// limits reports whether a range is narrow enough, and has addresses we can see.
// A private one never reaches us, so the key would just stop working. Loopback
// is fine: it is how the app is called in development.
func limits(prefix netip.Prefix) bool {
	addr, widest := prefix.Addr(), WidestIPv6
	if addr.Is4() {
		widest = WidestIPv4
	}
	return prefix.Bits() >= widest && !addr.IsPrivate() && !addr.IsUnspecified()
}

// parseAddress reads one address or range, IPv4 or IPv6. An address is a range
// of one.
func parseAddress(entry string) (netip.Prefix, error) {
	if strings.Contains(entry, "/") {
		prefix, err := netip.ParsePrefix(entry)
		// An IPv4 range written as IPv6 would match nothing.
		if err != nil || prefix.Addr().Is4In6() {
			return netip.Prefix{}, &AddressError{Entry: entry}
		}
		return prefix.Masked(), nil
	}
	addr, err := netip.ParseAddr(entry)
	if err != nil || addr.Zone() != "" {
		return netip.Prefix{}, &AddressError{Entry: entry}
	}
	addr = addr.Unmap()
	return netip.PrefixFrom(addr, addr.BitLen()), nil
}
