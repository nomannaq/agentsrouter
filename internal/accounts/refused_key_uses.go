package accounts

import (
	"context"
	"fmt"
	"log/slog"
	"net/netip"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// maxRefusedNetworks is about how many networks are kept for one key: requests at
// the same moment can add a few more. Whoever tries it from more has made the point.
const maxRefusedNetworks = 100

const recordRefusedTimeout = 2 * time.Second

// RefusedKeyUse is a network from which a key was refused, because the key's
// list doesn't have it. The key itself was right.
type RefusedKeyUse struct {
	KeyID   int64
	KeyName string
	Status  KeyStatus
	// Network is an IPv4 address, or an IPv6 /64: one connection has that many.
	Network     string
	FirstSeenAt time.Time
	LastSeenAt  time.Time
}

// RefusedKeyUses returns the latest 10 refused networks of each key in the org,
// so that one key can't push out the warning about another. Keys that don't
// work anymore come last.
func (s *Service) RefusedKeyUses(ctx context.Context, orgID int64) ([]RefusedKeyUse, error) {
	var rows []struct {
		KeyID       int64      `db:"api_key_id"`
		KeyName     string     `db:"name"`
		State       KeyState   `db:"state"`
		ExpiresAt   *time.Time `db:"expires_at"`
		Network     string     `db:"network"`
		FirstSeenAt time.Time  `db:"first_seen_at"`
		LastSeenAt  time.Time  `db:"last_seen_at"`
	}
	now := date.Now(ctx)
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		return db.SelectInto(ctx, &rows, `
			select api_key_id, name, state, expires_at, network, first_seen_at, last_seen_at
			from (
				select *, row_number() over (partition by api_key_id order by last_seen_at desc, network) as place
				from refused_key_uses where org_id = ?
			) as uses
			join api_keys on api_keys.org_id = uses.org_id and api_keys.id = api_key_id
			where place <= 10
			order by state = 'active' and (expires_at is null or expires_at > ?) desc, last_seen_at desc, api_key_id, network
			limit 100`, orgID, now)
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: refused key uses: %w", err)
	}

	uses := make([]RefusedKeyUse, 0, len(rows))
	for _, row := range rows {
		uses = append(uses, RefusedKeyUse{
			KeyID: row.KeyID, KeyName: row.KeyName, Status: Key{State: row.State, ExpiresAt: row.ExpiresAt}.Status(now),
			Network: row.Network, FirstSeenAt: row.FirstSeenAt, LastSeenAt: row.LastSeenAt,
		})
	}
	return uses, nil
}

// PruneRefusedKeyUses deletes networks that weren't seen for 90 days.
func (s *Service) PruneRefusedKeyUses(ctx context.Context) error {
	if _, err := db.Exec(ctx, "select prune_refused_key_uses()"); err != nil {
		return fmt.Errorf("accounts: prune refused key uses: %w", err)
	}
	return nil
}

// recordRefusedUse remembers where a key was refused, at most once a minute for
// each network. The key stays refused when this fails, so it only logs. It also
// finishes when the caller hangs up, or a thief could stay unseen that way.
func recordRefusedUse(ctx context.Context, orgID, keyID int64, ip string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordRefusedTimeout)
	defer cancel()

	network, err := networkOf(ip)
	if err == nil {
		err = inOrg(ctx, orgID, func(ctx context.Context) error {
			return saveRefusedUse(ctx, orgID, keyID, network)
		})
	}
	if err != nil {
		slog.WarnContext(ctx, "record refused key use", "org_id", orgID, "key_id", keyID, "error", err)
	}
}

func saveRefusedUse(ctx context.Context, orgID, keyID int64, network string) error {
	now := date.Now(ctx)
	_, err := db.Exec(ctx, `
		with known as (
			select network, last_seen_at from refused_key_uses where org_id = ? and api_key_id = ?
		)
		insert into refused_key_uses (org_id, api_key_id, network, first_seen_at, last_seen_at)
		select ?, ?, ?, ?, ?
		where not exists (select from known where network = ? and last_seen_at > ?)
			and (exists (select from known where network = ?) or (select count(*) from known) < ?)
		on conflict (org_id, api_key_id, network) do update set last_seen_at = excluded.last_seen_at`,
		orgID, keyID,
		orgID, keyID, network, now, now,
		network, now.Add(-time.Minute),
		network, maxRefusedNetworks)
	return err
}

// forgetAllowed deletes the networks that a key's new list has all of, or every
// one when the key may be used from anywhere. They aren't worth a warning anymore,
// and would leave less room for others. The caller runs it inside inOrg.
func forgetAllowed(ctx context.Context, orgID, keyID int64, allowed []string) error {
	_, err := db.Exec(ctx, `
		delete from refused_key_uses
		where org_id = ? and api_key_id = ? and (?::text[] is null or network::inet <<= any(?::text[]::inet[]))`,
		orgID, keyID, allowed, allowed)
	return err
}

// networkOf returns an IPv4 address as it is, and an IPv6 address's /64.
func networkOf(ip string) (string, error) {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return "", err
	}
	addr = addr.Unmap()
	if addr.Is4() {
		return addr.String(), nil
	}
	return netip.PrefixFrom(addr.WithZone(""), 64).Masked().String(), nil
}
