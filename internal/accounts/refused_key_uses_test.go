package accounts_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/internal/accounts"
	"app/tests"
)

type refusedFixture struct {
	client *laraveltest.Client
	svc    *accounts.Service
	org    int64
	user   int64
	key    int64
	secret string
}

func newRefused(t *testing.T) refusedFixture {
	t.Helper()
	client := tests.New(t)
	client.Freeze()
	owner, org := tests.VerifiedUser(t, client)
	svc := tests.Accounts(t)
	secret, key, err := svc.CreateKey(client.Context(), org, owner.ID, "ci", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	return refusedFixture{client, svc, org, owner.ID, key, secret}
}

func (f refusedFixture) refuse(t *testing.T, ip string) {
	t.Helper()
	if _, _, err := f.svc.Authenticate(f.client.Context(), f.secret, ip); !errors.Is(err, accounts.ErrAddressNotAllowed) {
		t.Fatalf("%s: %v, want ErrAddressNotAllowed", ip, err)
	}
}

func (f refusedFixture) uses(t *testing.T) []accounts.RefusedKeyUse {
	t.Helper()
	uses, err := f.svc.RefusedKeyUses(f.client.Context(), f.org)
	if err != nil {
		t.Fatal(err)
	}
	return uses
}

// kept counts the stored networks, also those that aren't shown.
func (f refusedFixture) kept(t *testing.T) int {
	t.Helper()
	var row struct {
		N int `db:"n"`
	}
	err := accounts.InOrg(f.client.Context(), f.org, func(ctx context.Context) error {
		return db.SelectOneInto(ctx, &row, "select count(*) as n from refused_key_uses")
	})
	if err != nil {
		t.Fatal(err)
	}
	return row.N
}

func TestRefusedKeyUses(t *testing.T) {
	f := newRefused(t)
	f.refuse(t, "198.51.100.9")
	first := f.uses(t)[0]
	if first.Network != "198.51.100.9" || first.KeyID != f.key || first.KeyName != "ci" || first.Status != accounts.KeyStatusActive || !first.FirstSeenAt.Equal(first.LastSeenAt) {
		t.Fatalf("%+v", first)
	}

	// Written at most once a minute.
	f.client.Travel(59 * time.Second)
	f.refuse(t, "198.51.100.9")
	if use := f.uses(t)[0]; !use.LastSeenAt.Equal(first.LastSeenAt) {
		t.Errorf("last seen %v after 59 seconds, want %v", use.LastSeenAt, first.LastSeenAt)
	}
	f.client.Travel(2 * time.Second)
	f.refuse(t, "::ffff:198.51.100.9")
	uses := f.uses(t)
	if len(uses) != 1 || uses[0].LastSeenAt.Sub(first.LastSeenAt) != 61*time.Second || !uses[0].FirstSeenAt.Equal(first.FirstSeenAt) {
		t.Fatalf("after a minute: %+v", uses)
	}

	// One IPv6 connection has a whole /64, so it is one row. The latest comes first.
	f.client.Travel(time.Second)
	f.refuse(t, "2001:db8:1:1::5")
	f.refuse(t, "2001:db8:1:1:ffff::6")
	if uses := f.uses(t); len(uses) != 2 || uses[0].Network != "2001:db8:1:1::/64" {
		t.Fatalf("with IPv6: %+v", uses)
	}

	// An address the key may be used from now isn't worth a warning. One address
	// of a network doesn't vouch for the rest of it.
	list := []string{"198.51.100.0/24", "2001:db8:1:1::5"}
	if err := f.svc.LimitKeyAddresses(f.client.Context(), f.org, f.user, f.key, list); err != nil {
		t.Fatal(err)
	}
	if uses := f.uses(t); len(uses) != 1 || uses[0].Network != "2001:db8:1:1::/64" {
		t.Fatalf("after allowing an address: %+v", uses)
	}

	if err := f.svc.RevokeKey(f.client.Context(), f.org, f.user, f.key); err != nil {
		t.Fatal(err)
	}
	if uses := f.uses(t); len(uses) != 1 || uses[0].Status != accounts.KeyStatusDeleted {
		t.Fatalf("after revoking: %+v", uses)
	}
}

// One key's many networks must not push out the warning about another key.
func TestRefusedKeyUsesOfOtherKeysStayVisible(t *testing.T) {
	f := newRefused(t)
	ctx := f.client.Context()
	stolen, _, err := f.svc.CreateKey(ctx, f.org, f.user, "stolen", nil, accounts.OnlyFrom([]string{"203.0.113.7"}))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.Authenticate(ctx, stolen, "192.0.2.66"); !errors.Is(err, accounts.ErrAddressNotAllowed) {
		t.Fatal(err)
	}
	f.client.Travel(time.Second)
	for i := range 100 {
		f.refuse(t, fmt.Sprintf("198.51.100.%d", i))
	}
	if uses := f.uses(t); len(uses) != 11 || uses[10].KeyName != "stolen" {
		t.Errorf("both keys: %+v", uses)
	}
	if err := f.svc.DisableKey(ctx, f.org, f.user, f.key); err != nil {
		t.Fatal(err)
	}
	if uses := f.uses(t); len(uses) != 11 || uses[0].KeyName != "stolen" || uses[1].Status != accounts.KeyStatusDisabled {
		t.Errorf("a disabled key comes last: %+v", uses)
	}
}

// Networks that the owner allows leave room for the next stranger.
func TestAllowingAddressesForgetsThem(t *testing.T) {
	f := newRefused(t)
	ctx := f.client.Context()
	for i := range 100 {
		f.refuse(t, fmt.Sprintf("198.51.100.%d", i))
	}
	if err := f.svc.LimitKeyAddresses(ctx, f.org, f.user, f.key, []string{"198.51.100.0/24"}); err != nil {
		t.Fatal(err)
	}
	f.refuse(t, "192.0.2.66")
	if uses := f.uses(t); len(uses) != 1 || uses[0].Network != "192.0.2.66" {
		t.Errorf("after allowing the 100: %+v", uses)
	}

	if err := f.svc.LimitKeyAddresses(ctx, f.org, f.user, f.key, nil); err != nil {
		t.Fatal(err)
	}
	if n := f.kept(t); n != 0 {
		t.Errorf("%d networks left for a key that works anywhere", n)
	}
}

// An address we can't read is refused, and there is nothing to show.
func TestUnreadableAddressesAreRefused(t *testing.T) {
	f := newRefused(t)
	f.refuse(t, "")
	f.refuse(t, "not an address")
	if n := f.kept(t); n != 0 {
		t.Errorf("%d recorded", n)
	}
}

func TestRefusedKeyUsesStayInTheirOrg(t *testing.T) {
	f := newRefused(t)
	f.refuse(t, "198.51.100.9")
	_, other := tests.VerifiedUser(t, f.client)
	uses, err := f.svc.RefusedKeyUses(f.client.Context(), other)
	if err != nil || len(uses) != 0 {
		t.Errorf("another org sees %+v, %v", uses, err)
	}
}

// Whoever has a stolen key can't fill the table, and can't stay unseen by
// hanging up at once.
func TestRefusedKeyUsesAreLimited(t *testing.T) {
	f := newRefused(t)
	ctx, hangUp := context.WithCancel(f.client.Context())
	hangUp()
	accounts.RecordRefusedUse(ctx, f.org, f.key, "198.51.100.0")
	if uses := f.uses(t); len(uses) != 1 {
		t.Fatalf("after hanging up: %+v", uses)
	}
	for i := range 105 {
		f.refuse(t, fmt.Sprintf("198.51.100.%d", i))
	}
	if n := f.kept(t); n != 100 {
		t.Errorf("%d networks, want 100", n)
	}
	if n := len(f.uses(t)); n != 10 {
		t.Errorf("%d networks shown, want 10", n)
	}

	// The ones we know are still updated.
	f.client.Travel(2 * time.Minute)
	f.refuse(t, "198.51.100.3")
	if use := f.uses(t)[0]; use.Network != "198.51.100.3" || use.FirstSeenAt.Equal(use.LastSeenAt) {
		t.Errorf("a known network at the limit: %+v", use)
	}
}

func TestPruneRefusedKeyUses(t *testing.T) {
	f := newRefused(t)
	f.refuse(t, "198.51.100.1")
	f.refuse(t, "198.51.100.2")
	execInOrg(t, f.client.Context(), f.org, "update refused_key_uses set last_seen_at = now() - interval '91 days' where network = '198.51.100.1'")
	execInOrg(t, f.client.Context(), f.org, "update refused_key_uses set last_seen_at = now() - interval '89 days' where network = '198.51.100.2'")
	if err := f.svc.PruneRefusedKeyUses(f.client.Context()); err != nil {
		t.Fatal(err)
	}
	if uses := f.uses(t); len(uses) != 1 || uses[0].Network != "198.51.100.2" {
		t.Errorf("left: %+v", uses)
	}
}
