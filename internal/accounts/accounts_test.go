package accounts_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/internal/accounts"
	"app/models"
	"app/tests"
)

func TestCreateOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user, orgID := createOrg(t, ctx, client, "Ada")

	err := accounts.InOrg(client.Context(), orgID, func(ctx context.Context) error {
		name, err := db.SelectOne[string](ctx, "select name from orgs where id = ?", orgID)
		if err != nil {
			return err
		}
		if name != "Ada" {
			t.Fatalf("org name = %q, want Ada", name)
		}

		type membership struct {
			UserID int64  `db:"user_id"`
			Role   string `db:"role"`
		}
		rows, err := db.Select[membership](ctx, "select user_id, role from memberships where org_id = ?", orgID)
		if err != nil {
			return err
		}
		if len(rows) != 1 || rows[0].UserID != user.ID || rows[0].Role != string(accounts.RoleOwner) {
			t.Fatalf("memberships = %+v, want one owner membership for user %d", rows, user.ID)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditOrgCreated)
	wantEvent(t, event, accounts.AuditOrgCreated, user.ID, orgID, "")
}

func TestRenameOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	owner, orgID := createOrg(t, ctx, client, "Ada")

	if err := svc.RenameOrg(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "Ada Ltd"); err != nil {
		t.Fatal(err)
	}
	event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditOrgRenamed)
	wantEvent(t, event, accounts.AuditOrgRenamed, owner.ID, orgID, "")
	if name, _ := orgSnapshot(t, ctx, orgID); name != "Ada Ltd" {
		t.Fatalf("name = %q, want Ada Ltd", name)
	}

	admin := client.Create(factories.User)
	addMember(t, ctx, orgID, admin.ID, accounts.RoleAdmin, time.Now())
	if err := svc.RenameOrg(ctx, orgID, accounts.Actor{UserID: admin.ID, Role: accounts.RoleAdmin}, "Nope"); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("admin rename: %v, want ErrRoleTooHigh", err)
	}

	member := client.Create(factories.User)
	addMember(t, ctx, orgID, member.ID, accounts.RoleMember, time.Now())
	if err := svc.RenameOrg(ctx, orgID, accounts.Actor{UserID: member.ID, Role: accounts.RoleMember}, "Nope"); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("member rename: %v, want ErrRoleTooHigh", err)
	}
	if n := countAction(auditEvents(t, ctx, orgID), accounts.AuditOrgRenamed); n != 1 {
		t.Fatalf("org.renamed = %d, want 1", n)
	}

	_, updated := orgSnapshot(t, ctx, orgID)
	if err := svc.RenameOrg(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "Ada Ltd"); err != nil {
		t.Fatal(err)
	}
	if n := countAction(auditEvents(t, ctx, orgID), accounts.AuditOrgRenamed); n != 1 {
		t.Fatalf("org.renamed after the same name = %d, want 1", n)
	}
	name, again := orgSnapshot(t, ctx, orgID)
	if name != "Ada Ltd" {
		t.Fatalf("name = %q, want Ada Ltd", name)
	}
	if !again.Equal(updated) {
		t.Fatalf("updated_at = %s, want %s", again, updated)
	}
}

func TestOrgRowsAreHiddenWithoutTheSetting(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, orgA := createOrg(t, ctx, client, "A")
	createOrg(t, ctx, client, "B")

	if got := count(t, ctx, "select count(*) from orgs"); got != 0 {
		t.Fatalf("orgs = %d, want 0", got)
	}
	if got := count(t, ctx, "select count(*) from memberships"); got != 0 {
		t.Fatalf("memberships = %d, want 0", got)
	}

	if err := accounts.InOrg(ctx, orgA, func(ctx context.Context) error {
		if got := count(t, ctx, "select count(*) from orgs"); got != 1 {
			t.Fatalf("orgs inside InOrg = %d, want 1", got)
		}

		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// The setting set inside that transaction must not survive it: ''::bigint errors.
	if got, err := db.SelectOne[int64](ctx, "select count(*) from orgs"); err != nil || got != 0 {
		t.Fatalf("orgs after InOrg = %d, %v; want 0, nil", got, err)
	}
}

func TestInOrgHidesTheOtherOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	userA, orgA := createOrg(t, ctx, client, "A")
	userB, orgB := createOrg(t, ctx, client, "B")

	err := accounts.InOrg(ctx, orgA, func(ctx context.Context) error {
		if got := count(t, ctx, "select count(*) from orgs"); got != 1 {
			t.Fatalf("orgs = %d, want 1", got)
		}
		if _, err := db.SelectOne[int64](ctx, "select id from orgs where id = ?", orgB); !db.IsNotFound(err) {
			t.Fatalf("org B visible: %v", err)
		}
		if got := count(t, ctx, "select count(*) from memberships"); got != 1 {
			t.Fatalf("memberships = %d, want 1", got)
		}
		if got, err := db.SelectOne[int64](ctx, "select count(*) from memberships where user_id = ?", userB.ID); err != nil || got != 0 {
			t.Fatalf("org B memberships = %d, %v; want 0, nil", got, err)
		}

		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx,
				"insert into memberships (org_id, user_id, role) values (?, ?, ?)",
				orgB, userA.ID, string(accounts.RoleMember),
			)

			return err
		})
		var queryErr *db.QueryError
		if !errors.As(err, &queryErr) || queryErr.Code != "42501" {
			t.Fatalf("insert membership for org B: %v, want SQLSTATE 42501", err)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestInOrgRestoresTheOuterOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_, orgA := createOrg(t, ctx, client, "A")
	_, orgB := createOrg(t, ctx, client, "B")

	err := accounts.InOrg(ctx, orgA, func(ctx context.Context) error {
		if err := accounts.InOrg(ctx, orgB, func(ctx context.Context) error {
			wantOnly(t, ctx, orgB)

			return nil
		}); err != nil {
			return err
		}
		wantOnly(t, ctx, orgA)

		stop := errors.New("stop")
		err := accounts.InOrg(ctx, orgB, func(ctx context.Context) error {
			return stop
		})
		if !errors.Is(err, stop) {
			t.Fatalf("inner error = %v, want stop", err)
		}
		wantOnly(t, ctx, orgA)

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestOrgIDs(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)

	user := client.Create(factories.User)
	other := client.Create(factories.User)
	none := client.Create(factories.User)

	got, err := svc.OrgIDs(ctx, none.ID)
	if err != nil || len(got) != 0 {
		t.Fatalf("orgs = %v, %v; want none", got, err)
	}

	first, err := svc.CreateOrg(ctx, user.ID, "First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := svc.CreateOrg(ctx, user.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateOrg(ctx, other.ID, "Other"); err != nil {
		t.Fatal(err)
	}

	got, err = svc.OrgIDs(ctx, user.ID)
	if err != nil || len(got) != 2 || got[0] != first || got[1] != second {
		t.Fatalf("orgs = %v, %v; want [%d %d]", got, err, first, second)
	}
}

func TestRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user, orgID := createOrg(t, ctx, client, "Ada")
	other := client.Create(factories.User)
	svc := tests.Accounts(t)

	role, err := svc.Role(ctx, orgID, user.ID)
	if err != nil || role != accounts.RoleOwner {
		t.Fatalf("role = %q, %v; want owner", role, err)
	}

	if _, err := svc.Role(ctx, orgID, other.ID); !errors.Is(err, accounts.ErrNotMember) {
		t.Fatalf("other user: %v, want ErrNotMember", err)
	}

	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update orgs set deleted_at = ? where id = ?", date.Now(ctx), orgID)

		return err
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.Role(ctx, orgID, user.ID); !errors.Is(err, accounts.ErrNotMember) {
		t.Fatalf("deleted org: %v, want ErrNotMember", err)
	}
}

func TestParseRole(t *testing.T) {
	for _, role := range []accounts.Role{accounts.RoleOwner, accounts.RoleAdmin, accounts.RoleMember} {
		got, err := accounts.ParseRole(string(role))
		if err != nil || got != role {
			t.Fatalf("ParseRole(%q) = %q, %v", role, got, err)
		}
	}

	got, err := accounts.ParseRole("nope")
	if got != "" || !errors.Is(err, accounts.ErrInvalidRole) || err.Error() != `accounts: parse role: invalid role: "nope"` {
		t.Fatalf("ParseRole(%q) = %q, %v", "nope", got, err)
	}
}

func TestCreateKeyAuthenticates(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createOrg(t, ctx, client, "Ada")

	key, id, err := svc.CreateKey(ctx, orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	gotOrg, gotID, err := svc.Authenticate(ctx, key, "")
	if err != nil || gotOrg != orgID || gotID != id {
		t.Fatalf("Authenticate = %d, %d, %v; want %d, %d, nil", gotOrg, gotID, err, orgID, id)
	}

	until := time.Now().Add(time.Hour)
	expiring, expiringID, err := svc.CreateKey(ctx, orgID, user.ID, "expiring", &until)
	if err != nil {
		t.Fatal(err)
	}
	gotOrg, gotID, err = svc.Authenticate(ctx, expiring, "")
	if err != nil || gotOrg != orgID || gotID != expiringID {
		t.Fatalf("expiring key = %d, %d, %v; want %d, %d, nil", gotOrg, gotID, err, orgID, expiringID)
	}

	err = accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		type stored struct {
			Hash          string `db:"hash"`
			DisplayPrefix string `db:"display_prefix"`
			HashVersion   int16  `db:"hash_version"`
		}
		row, err := db.SelectOne[stored](ctx, "select hash, display_prefix, hash_version from api_keys where id = ?", id)
		if err != nil {
			return err
		}
		if row.Hash == "" || row.Hash == key {
			t.Fatal("stored hash is empty or equal to the key")
		}
		if row.DisplayPrefix != key[:12] {
			t.Fatalf("display_prefix = %q, want the first 12 characters", row.DisplayPrefix)
		}
		if row.HashVersion != 1 {
			t.Fatalf("hash_version = %d, want 1", row.HashVersion)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := svc.Authenticate(ctx, "nope", ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("malformed key: %v, want ErrInvalidKey", err)
	}
	if _, _, err := svc.Authenticate(ctx, accounts.NewKey(rand.Text()), ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("unknown key: %v, want ErrInvalidKey", err)
	}
}

func TestUnusableKeysAreRejected(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createOrg(t, ctx, client, "Ada")

	revoked, revokedID, err := svc.CreateKey(ctx, orgID, user.ID, "revoked", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeKey(ctx, orgID, user.ID, revokedID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, revoked, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("revoked: %v, want ErrInvalidKey", err)
	}

	past := time.Now().Add(-time.Hour)
	expired, _, err := svc.CreateKey(ctx, orgID, user.ID, "expired", &past)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, expired, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("expired: %v, want ErrInvalidKey", err)
	}

	doomed, _, err := svc.CreateKey(ctx, orgID, user.ID, "doomed", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update orgs set deleted_at = ? where id = ?", date.Now(ctx), orgID)

		return err
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.Authenticate(ctx, doomed, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("deleted org: %v, want ErrInvalidKey", err)
	}
}

func TestKeysAreScopedToTheOrg(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	userA, orgA := createOrg(t, ctx, client, "A")
	userB, orgB := createOrg(t, ctx, client, "B")

	_, first, err := svc.CreateKey(ctx, orgA, userA.ID, "first", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := svc.CreateKey(ctx, orgA, userA.ID, "second", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, foreign, err := svc.CreateKey(ctx, orgB, userB.ID, "foreign", nil)
	if err != nil {
		t.Fatal(err)
	}

	got, err := svc.Keys(ctx, orgA)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(got))
	for i, key := range got {
		ids[i] = key.ID
	}
	if len(got) != 2 || got[0].ID != second || got[1].ID != first {
		t.Fatalf("keys = %v, want [%d %d]", ids, second, first)
	}
	for _, key := range got {
		if key.ID == foreign {
			t.Fatalf("org A lists org B's key %d", foreign)
		}
	}
}

func TestRevokeKey(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	userA, orgA := createOrg(t, ctx, client, "A")
	userB, orgB := createOrg(t, ctx, client, "B")

	_, id, err := svc.CreateKey(ctx, orgA, userA.ID, "mine", nil)
	if err != nil {
		t.Fatal(err)
	}
	other, otherID, err := svc.CreateKey(ctx, orgB, userB.ID, "theirs", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.RevokeKey(ctx, orgA, userA.ID, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeKey(ctx, orgA, userA.ID, id); err != nil {
		t.Fatalf("second revoke: %v, want nil", err)
	}
	if err := svc.RevokeKey(ctx, orgA, userA.ID, otherID); !errors.Is(err, accounts.ErrKeyNotFound) {
		t.Fatalf("revoke org B's key from org A: %v, want ErrKeyNotFound", err)
	}
	if _, _, err := svc.Authenticate(ctx, other, ""); err != nil {
		t.Fatalf("org B's key after the refused revoke: %v", err)
	}

	listed, err := svc.Keys(ctx, orgA)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].ID != id || listed[0].RevokedAt == nil {
		t.Fatal("revoked key is not listed as revoked")
	}
}

func TestAuthenticateTouchesLastUsedAtOnceAMinute(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, orgID := createOrg(t, ctx, client, "Ada")

	key, id, err := svc.CreateKey(ctx, orgID, user.ID, "ci", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := lastUsedAt(t, svc, ctx, orgID, id); got != nil {
		t.Fatalf("last_used_at before authenticate = %v, want nil", got)
	}
	if _, _, err := svc.Authenticate(ctx, key, ""); err != nil {
		t.Fatal(err)
	}
	first := lastUsedAt(t, svc, ctx, orgID, id)
	if first == nil {
		t.Fatal("last_used_at was not set")
	}
	if _, _, err := svc.Authenticate(ctx, key, ""); err != nil {
		t.Fatal(err)
	}
	second := lastUsedAt(t, svc, ctx, orgID, id)
	if second == nil || !second.Equal(*first) {
		t.Fatalf("last_used_at = %v after a second call, want %v", second, first)
	}
}

func TestNewRejectsAShortKeySecret(t *testing.T) {
	providerKeys, err := accounts.NewKeyring(1, map[uint8][]byte{1: make([]byte, 32)})
	if err != nil {
		t.Fatal(err)
	}
	deny := func(string) bool { return false }
	if _, err := accounts.New(bytes.Repeat([]byte{1}, 31), providerKeys, deny); !errors.Is(err, accounts.ErrWeakKeySecret) {
		t.Fatalf("31 bytes: %v, want ErrWeakKeySecret", err)
	}
	if _, err := accounts.New(bytes.Repeat([]byte{1}, 32), providerKeys, deny); err != nil {
		t.Fatalf("32 bytes: %v", err)
	}
}

func lastUsedAt(t *testing.T, svc *accounts.Service, ctx context.Context, orgID, keyID int64) *time.Time {
	t.Helper()

	keys, err := svc.Keys(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if key.ID == keyID {
			return key.LastUsedAt
		}
	}
	t.Fatalf("key %d is not listed", keyID)

	return nil
}

func createOrg(t *testing.T, ctx context.Context, client *laraveltest.Client, name string) (models.User, int64) {
	t.Helper()

	user := client.Create(factories.User)
	orgID, err := tests.Accounts(t).CreateOrg(ctx, user.ID, name)
	if err != nil {
		t.Fatal(err)
	}

	return user, orgID
}

func count(t *testing.T, ctx context.Context, query string) int64 {
	t.Helper()

	n, err := db.SelectOne[int64](ctx, query)
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func wantOnly(t *testing.T, ctx context.Context, orgID int64) {
	t.Helper()

	if got := count(t, ctx, "select count(*) from orgs"); got != 1 {
		t.Fatalf("orgs = %d, want 1", got)
	}
	if got := count(t, ctx, "select count(*) from memberships"); got != 1 {
		t.Fatalf("memberships = %d, want 1", got)
	}
	id, err := db.SelectOne[int64](ctx, "select id from orgs")
	if err != nil {
		t.Fatal(err)
	}
	if id != orgID {
		t.Fatalf("visible org = %d, want %d", id, orgID)
	}
}

func TestInvitationStateCheckMatchesGo(t *testing.T) {
	client := tests.New(t)
	def, err := db.SelectOne[string](client.Context(), "select pg_get_constraintdef(oid) from pg_constraint where conname = 'invitations_state_check'")
	if err != nil {
		t.Fatal(err)
	}

	got := map[string]bool{}
	for _, match := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(def, -1) {
		got[match[1]] = true
	}
	want := []accounts.InvitationState{accounts.InvitationPending, accounts.InvitationAccepted, accounts.InvitationDeclined, accounts.InvitationRevoked, accounts.InvitationExpired}
	if len(got) != len(want) {
		t.Fatalf("check %s has %d values, want %d", def, len(got), len(want))
	}
	for _, state := range want {
		if !got[string(state)] {
			t.Errorf("check %s does not name %s", def, state)
		}
	}
}

func TestInviteAndAcceptCreatesTheMembership(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)

	token, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, "  "+strings.ToUpper(invitee.Email)+"  ", accounts.RoleAdmin)
	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		row, err := db.SelectOne[struct {
			Email string `db:"email"`
			Hash  string `db:"token_hash"`
		}](ctx, "select email, token_hash from invitations where id = ?", id)
		if err != nil {
			return err
		}
		sum := sha256.Sum256([]byte(token))
		if row.Email != strings.ToLower(invitee.Email) || row.Hash != hex.EncodeToString(sum[:]) || row.Hash == token {
			t.Fatalf("stored invitation = %+v", row)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	joined, err := tests.Accounts(t).AcceptInvitation(ctx, token, invitee.ID, invitee.Email)
	if err != nil {
		t.Fatal(err)
	}
	if joined.OrgID != orgID {
		t.Fatalf("org = %d, want %d", joined.OrgID, orgID)
	}
	if got := membershipRole(t, ctx, orgID, invitee.ID); got != string(accounts.RoleAdmin) {
		t.Fatalf("role = %s, want admin", got)
	}
	if _, err := tests.Accounts(t).AcceptInvitation(ctx, token, invitee.ID, invitee.Email); err != nil {
		t.Fatalf("second accept: %v", err)
	}
	if got := membershipCount(t, ctx, orgID, invitee.ID); got != 1 {
		t.Fatalf("memberships = %d, want 1", got)
	}
}

func TestAcceptWithADifferentEmailIsNotFound(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	other := client.Create(factories.User)
	token, _ := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)

	if _, err := tests.Accounts(t).AcceptInvitation(ctx, token, other.ID, other.Email); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("other email: %v, want ErrInvitationNotFound", err)
	}
	if got := membershipCount(t, ctx, orgID, other.ID); got != 0 {
		t.Fatalf("other memberships = %d, want 0", got)
	}
}

func TestAnExpiredInvitationIsNotPendingAndTheSweepExpiresIt(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	token, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)
	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update invitations set expires_at = now() - interval '1 day' where id = ?", id)

		return err
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := tests.Accounts(t).AcceptInvitation(ctx, token, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("accept expired: %v, want ErrInvitationNotPending", err)
	}
	// Still 'pending' in the table until the sweep, but onboarding neither lists nor accepts it.
	if pending, err := tests.Accounts(t).PendingInvitationsFor(ctx, invitee.Email); err != nil || len(pending) != 0 {
		t.Fatalf("pending = %+v, %v; want none", pending, err)
	}
	if _, err := tests.Accounts(t).AcceptInvitationByID(ctx, id, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("accept expired by id: %v, want ErrInvitationNotPending", err)
	}
	if err := tests.Accounts(t).DeclineInvitationByID(ctx, id, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("decline expired by id: %v, want ErrInvitationNotPending", err)
	}
	n, err := tests.Accounts(t).ExpireInvitations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expired = %d, want 1", n)
	}
	if got := invitationState(t, ctx, orgID, id); got != string(accounts.InvitationExpired) {
		t.Fatalf("state = %s, want expired", got)
	}
	if _, err := tests.Accounts(t).AcceptInvitation(ctx, token, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("accept after sweep: %v, want ErrInvitationNotPending", err)
	}
}

func TestARevokedInvitationCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	token, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)

	svc := tests.Accounts(t)
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, id); err != nil {
		t.Fatalf("second revoke: %v, want nil", err)
	}
	if _, err := svc.AcceptInvitation(ctx, token, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("accept revoked: %v, want ErrInvitationNotPending", err)
	}
}

func TestTheInviteeDeclines(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	other := client.Create(factories.User)
	token, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)

	svc := tests.Accounts(t)
	if err := svc.DeclineInvitation(ctx, token, other.ID, other.Email); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("decline with another email: %v, want ErrInvitationNotFound", err)
	}
	if err := svc.DeclineInvitation(ctx, token, invitee.ID, invitee.Email); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeclineInvitation(ctx, token, invitee.ID, invitee.Email); err != nil {
		t.Fatalf("second decline: %v, want nil", err)
	}
	if _, err := svc.AcceptInvitation(ctx, token, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("accept declined: %v, want ErrInvitationNotPending", err)
	}
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, id); !errors.Is(err, accounts.ErrInvalidTransition) {
		t.Fatalf("revoke declined: %v, want ErrInvalidTransition", err)
	}
	view, err := svc.InvitationFor(ctx, token, invitee.Email)
	if err != nil || view.State != accounts.InvitationDeclined {
		t.Fatalf("state = %s, %v; want declined", view.State, err)
	}

	// Declining frees the (org, email) slot, so the owner can invite again.
	invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)
}

func TestInvitationsByVerifiedEmail(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	other := client.Create(factories.User)
	_, revokedID := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)
	svc := tests.Accounts(t)
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, revokedID); err != nil {
		t.Fatal(err)
	}
	_, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleAdmin)

	pending, err := svc.PendingInvitationsFor(ctx, strings.ToUpper(invitee.Email))
	if err != nil || len(pending) != 1 || pending[0].ID != id || pending[0].OrgName != "Ada" || pending[0].Role != accounts.RoleAdmin {
		t.Fatalf("pending = %+v, %v; want only %d", pending, err, id)
	}
	if mine, err := svc.PendingInvitationsFor(ctx, other.Email); err != nil || len(mine) != 0 {
		t.Fatalf("other's pending = %+v, %v; want none", mine, err)
	}

	if _, err := svc.AcceptInvitationByID(ctx, id, other.ID, other.Email); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("accept with another email: %v, want ErrInvitationNotFound", err)
	}
	if err := svc.DeclineInvitationByID(ctx, id, other.ID, other.Email); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("decline with another email: %v, want ErrInvitationNotFound", err)
	}
	if _, err := svc.AcceptInvitationByID(ctx, revokedID, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("accept revoked: %v, want ErrInvitationNotPending", err)
	}

	view, err := svc.AcceptInvitationByID(ctx, id, invitee.ID, invitee.Email)
	if err != nil || view.OrgID != orgID {
		t.Fatalf("accept = %+v, %v", view, err)
	}
	if _, err := svc.AcceptInvitationByID(ctx, id, invitee.ID, invitee.Email); err != nil {
		t.Fatalf("second accept: %v, want nil", err)
	}
	if role, err := svc.Role(ctx, orgID, invitee.ID); err != nil || role != accounts.RoleAdmin {
		t.Fatalf("role = %s, %v; want admin", role, err)
	}
	if err := svc.DeclineInvitationByID(ctx, id, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("decline accepted: %v, want ErrInvitationNotPending", err)
	}
}

func TestARevokedInvitationCannotBeDeclined(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	token, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)

	svc := tests.Accounts(t)
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, id); err != nil {
		t.Fatal(err)
	}
	if err := svc.DeclineInvitation(ctx, token, invitee.ID, invitee.Email); !errors.Is(err, accounts.ErrInvitationNotPending) {
		t.Fatalf("decline revoked: %v, want ErrInvitationNotPending", err)
	}
}

func TestAnAdminCannotInviteAnOwner(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")

	if _, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleAdmin}, "new@example.com", accounts.RoleOwner); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("admin invites owner: %v, want ErrRoleTooHigh", err)
	}
}

func TestInvitingAMemberIsRefused(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")

	_, _, err := tests.Accounts(t).Invite(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, "  "+strings.ToUpper(owner.Email)+"  ", accounts.RoleMember)
	if !errors.Is(err, accounts.ErrAlreadyMember) {
		t.Fatalf("invite member: %v, want ErrAlreadyMember", err)
	}
}

func TestASecondPendingInviteIsRefusedUntilTheFirstIsRevoked(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	const email = "guest@example.com"

	_, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, email, accounts.RoleMember)
	if _, _, err := tests.Accounts(t).Invite(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, email, accounts.RoleAdmin); !errors.Is(err, accounts.ErrAlreadyInvited) {
		t.Fatalf("second invite: %v, want ErrAlreadyInvited", err)
	}
	if err := tests.Accounts(t).RevokeInvitation(ctx, orgID, owner.ID, id); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tests.Accounts(t).Invite(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, email, accounts.RoleMember); err != nil {
		t.Fatalf("invite after revoke: %v", err)
	}

	listed, err := tests.Accounts(t).Invitations(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || listed[0].Email != email || listed[0].Role != accounts.RoleMember || listed[0].InvitedBy == nil || *listed[0].InvitedBy != owner.ID {
		t.Fatalf("pending = %+v", listed)
	}
}

// The list says what happened to each invitation: open, declined or expired.
// Accepted ones are members, revoked ones were closed by the org, and anything
// closed over 30 days ago drops off.
func TestTheInvitationListShowsWhatHappened(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	svc := tests.Accounts(t)
	decliner := client.Create(factories.User)
	joiner := client.Create(factories.User)

	pendingID := inviteID(t, ctx, orgID, owner.ID, "pending@example.com")
	lateID := inviteID(t, ctx, orgID, owner.ID, "late@example.com")
	oldID := inviteID(t, ctx, orgID, owner.ID, "old@example.com")
	revokedID := inviteID(t, ctx, orgID, owner.ID, "revoked@example.com")
	declineToken, declinedID := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, decliner.Email, accounts.RoleMember)
	joinToken, _ := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, joiner.Email, accounts.RoleMember)

	if err := svc.DeclineInvitation(ctx, declineToken, decliner.ID, decliner.Email); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvitation(ctx, joinToken, joiner.ID, joiner.Email); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevokeInvitation(ctx, orgID, owner.ID, revokedID); err != nil {
		t.Fatal(err)
	}
	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		// Past its expiry but not yet swept: still 'pending' in the table.
		if _, err := db.Exec(ctx, "update invitations set expires_at = now() - interval '1 hour' where id = ?", lateID); err != nil {
			return err
		}
		_, err := db.Exec(ctx, "update invitations set state = 'expired', updated_at = now() - interval '31 days' where id = ?", oldID)

		return err
	}); err != nil {
		t.Fatal(err)
	}

	listed, err := svc.Invitations(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]accounts.InvitationState{}
	for _, row := range listed {
		got[row.ID] = row.State
	}
	want := map[int64]accounts.InvitationState{
		pendingID:  accounts.InvitationPending,
		lateID:     accounts.InvitationExpired,
		declinedID: accounts.InvitationDeclined,
	}
	if !maps.Equal(got, want) {
		t.Fatalf("listed states = %v, want %v", got, want)
	}
}

func inviteID(t *testing.T, ctx context.Context, orgID, ownerID int64, email string) int64 {
	t.Helper()
	_, id := invite(t, ctx, orgID, ownerID, accounts.RoleOwner, email, accounts.RoleMember)

	return id
}

func TestAnotherOrgCannotRevokeAnInvitation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgA := createOrg(t, ctx, client, "A")
	other, orgB := createOrg(t, ctx, client, "B")
	_, id := invite(t, ctx, orgA, owner.ID, accounts.RoleOwner, "a@example.com", accounts.RoleMember)

	if err := tests.Accounts(t).RevokeInvitation(ctx, orgB, other.ID, id); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("revoke from org B: %v, want ErrInvitationNotFound", err)
	}
	if got := invitationState(t, ctx, orgA, id); got != string(accounts.InvitationPending) {
		t.Fatalf("state = %s, want pending", got)
	}
}

func TestAcceptKeepsAnExistingRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	invitee := client.Create(factories.User)
	token, _ := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)
	if err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into memberships (org_id, user_id, role, created_at, updated_at) values (?, ?, ?, now(), now())", orgID, invitee.ID, accounts.RoleAdmin)

		return err
	}); err != nil {
		t.Fatal(err)
	}

	if _, err := tests.Accounts(t).AcceptInvitation(ctx, token, invitee.ID, invitee.Email); err != nil {
		t.Fatal(err)
	}
	if got := membershipRole(t, ctx, orgID, invitee.ID); got != string(accounts.RoleAdmin) {
		t.Fatalf("role = %s, want admin", got)
	}
	if got := membershipCount(t, ctx, orgID, invitee.ID); got != 1 {
		t.Fatalf("memberships = %d, want 1", got)
	}
}

// Accepting and revoking at the same moment: exactly one wins, and only an
// accepted invitation makes a member.
func TestConcurrentInvitationTransition(t *testing.T) {
	ctx := tests.Committed(t)
	svc := tests.Accounts(t)
	ownerID, orgID := tests.CommittedOrg(t, ctx)

	for range 10 {
		invitee, err := factories.User.Create(ctx)
		if err != nil {
			t.Fatal(err)
		}
		token, id := invite(t, ctx, orgID, ownerID, accounts.RoleOwner, invitee.Email, accounts.RoleMember)

		var acceptErr, revokeErr error
		var running sync.WaitGroup
		running.Go(func() { _, acceptErr = svc.AcceptInvitation(ctx, token, invitee.ID, invitee.Email) })
		running.Go(func() { revokeErr = svc.RevokeInvitation(ctx, orgID, ownerID, id) })
		running.Wait()

		if (acceptErr == nil) == (revokeErr == nil) {
			t.Fatalf("accept = %v, revoke = %v, want exactly one to succeed", acceptErr, revokeErr)
		}
		_, err = svc.Role(ctx, orgID, invitee.ID)
		if acceptErr == nil && err != nil {
			t.Fatalf("accepted invitation made no member: %v", err)
		}
		if acceptErr != nil && !errors.Is(err, accounts.ErrNotMember) {
			t.Fatalf("revoked invitation: role error = %v, want ErrNotMember", err)
		}
	}
}

func invite(t *testing.T, ctx context.Context, orgID, inviterID int64, inviterRole accounts.Role, email string, role accounts.Role) (string, int64) {
	t.Helper()

	token, id, err := tests.Accounts(t).Invite(ctx, orgID, accounts.Actor{UserID: inviterID, Role: inviterRole}, email, role)
	if err != nil {
		t.Fatal(err)
	}

	return token, id
}

func membershipRole(t *testing.T, ctx context.Context, orgID, userID int64) string {
	t.Helper()

	var role string
	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		role, err = db.SelectOne[string](ctx, "select role from memberships where org_id = ? and user_id = ?", orgID, userID)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func membershipCount(t *testing.T, ctx context.Context, orgID, userID int64) int64 {
	t.Helper()

	var n int64
	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		n, err = db.SelectOne[int64](ctx, "select count(*) from memberships where org_id = ? and user_id = ?", orgID, userID)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return n
}

func invitationState(t *testing.T, ctx context.Context, orgID, id int64) string {
	t.Helper()

	var state string
	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		var err error
		state, err = db.SelectOne[string](ctx, "select state from invitations where id = ?", id)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return state
}

func TestMembersListsOnlyThisOrgOwnersFirst(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	_, otherOrg := createOrg(t, ctx, client, "Other")
	early := client.Create(factories.User)
	late := client.Create(factories.User)
	outsider := client.Create(factories.User)
	addMember(t, ctx, orgID, early.ID, accounts.RoleMember, time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC))
	addMember(t, ctx, orgID, late.ID, accounts.RoleAdmin, time.Date(2030, 1, 2, 0, 0, 0, 0, time.UTC))
	addMember(t, ctx, otherOrg, outsider.ID, accounts.RoleMember, time.Now())

	rows, err := tests.Accounts(t).Members(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 ||
		rows[0].UserID != owner.ID || rows[0].Role != accounts.RoleOwner || rows[0].Name != owner.Name || rows[0].Email != owner.Email ||
		rows[1].UserID != early.ID || rows[1].Role != accounts.RoleMember ||
		rows[2].UserID != late.ID || rows[2].Role != accounts.RoleAdmin {
		t.Fatalf("members = %+v", rows)
	}
	for _, row := range rows {
		if row.UserID == outsider.ID {
			t.Fatal("another org's member is listed")
		}
	}
}

func TestChangeRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)

	steps := []struct {
		actor  accounts.Role
		target accounts.Role
		next   accounts.Role
		same   bool
		want   error
	}{
		{accounts.RoleOwner, accounts.RoleAdmin, accounts.RoleOwner, false, nil},
		{accounts.RoleOwner, accounts.RoleAdmin, accounts.RoleMember, false, nil},
		{accounts.RoleOwner, accounts.RoleMember, accounts.RoleAdmin, false, nil},
		{accounts.RoleOwner, accounts.RoleMember, accounts.RoleMember, false, nil},
		{accounts.RoleAdmin, accounts.RoleMember, accounts.RoleAdmin, false, nil},
		{accounts.RoleAdmin, accounts.RoleAdmin, accounts.RoleMember, true, nil},
		{accounts.RoleAdmin, accounts.RoleMember, accounts.RoleOwner, false, accounts.ErrRoleTooHigh},
		{accounts.RoleAdmin, accounts.RoleOwner, accounts.RoleAdmin, false, accounts.ErrRoleTooHigh},
		{accounts.RoleAdmin, accounts.RoleOwner, accounts.RoleMember, false, accounts.ErrRoleTooHigh},
		{accounts.RoleAdmin, accounts.RoleOwner, accounts.RoleOwner, false, accounts.ErrRoleTooHigh},
		{accounts.RoleMember, accounts.RoleMember, accounts.RoleMember, true, nil},
		{accounts.RoleMember, accounts.RoleMember, accounts.RoleAdmin, true, accounts.ErrRoleTooHigh},
		{accounts.RoleMember, accounts.RoleMember, accounts.RoleOwner, false, accounts.ErrRoleTooHigh},
		{accounts.RoleMember, accounts.RoleAdmin, accounts.RoleMember, false, accounts.ErrRoleTooHigh},
		{accounts.RoleMember, accounts.RoleOwner, accounts.RoleMember, false, accounts.ErrRoleTooHigh},
	}
	for _, step := range steps {
		name := string(step.actor) + " changes " + string(step.target) + " to " + string(step.next)
		if step.same {
			name += " self"
		}
		t.Run(name, func(t *testing.T) {
			owner, orgID := createOrg(t, ctx, client, "Ada")
			actorID := owner.ID
			if step.actor != accounts.RoleOwner {
				actor := client.Create(factories.User)
				actorID = actor.ID
				addMember(t, ctx, orgID, actorID, step.actor, time.Now())
			}
			targetID := actorID
			if !step.same && step.target == accounts.RoleOwner {
				targetID = owner.ID
			}
			if !step.same && step.target != accounts.RoleOwner {
				person := client.Create(factories.User)
				targetID = person.ID
				addMember(t, ctx, orgID, targetID, step.target, time.Now())
			}

			err := svc.ChangeRole(ctx, orgID, accounts.Actor{UserID: actorID, Role: step.actor}, targetID, step.next)
			if step.want != nil {
				if !errors.Is(err, step.want) {
					t.Fatalf("change role: %v, want %v", err, step.want)
				}
				if got := membershipRole(t, ctx, orgID, targetID); got != string(step.target) {
					t.Fatalf("role = %s, want %s", got, step.target)
				}

				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := membershipRole(t, ctx, orgID, targetID); got != string(step.next) {
				t.Fatalf("role = %s, want %s", got, step.next)
			}
		})
	}
}

func TestChangeRoleRefusesAMissingMember(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	other := client.Create(factories.User)

	err := tests.Accounts(t).ChangeRole(client.Context(), orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, other.ID, accounts.RoleMember)
	if !errors.Is(err, accounts.ErrNotMember) {
		t.Fatalf("change role: %v, want ErrNotMember", err)
	}
}

func TestDemotingTheLastOwnerIsRefused(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")

	err := tests.Accounts(t).ChangeRole(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, owner.ID, accounts.RoleAdmin)
	if !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("change role: %v, want ErrLastOwner", err)
	}
	if got := membershipRole(t, ctx, orgID, owner.ID); got != string(accounts.RoleOwner) {
		t.Fatalf("role = %s, want owner", got)
	}
}

func TestOneOfTwoOwnersCanBeDemoted(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")
	second := client.Create(factories.User)
	addMember(t, ctx, orgID, second.ID, accounts.RoleOwner, time.Now())

	if err := tests.Accounts(t).ChangeRole(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, second.ID, accounts.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if got := membershipRole(t, ctx, orgID, second.ID); got != string(accounts.RoleAdmin) {
		t.Fatalf("role = %s, want admin", got)
	}
}

func TestRemoveMemberRevokesKeysInThisOrgOnly(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	person, home := createOrg(t, ctx, client, "Home")
	owner, orgID := createOrg(t, ctx, client, "Work")
	addMember(t, ctx, orgID, person.ID, accounts.RoleMember, time.Now())

	here, _, err := svc.CreateKey(ctx, orgID, person.ID, "here", nil)
	if err != nil {
		t.Fatal(err)
	}
	there, _, err := svc.CreateKey(ctx, home, person.ID, "there", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, person.ID); err != nil {
		t.Fatal(err)
	}
	if got := membershipCount(t, ctx, orgID, person.ID); got != 0 {
		t.Fatalf("memberships = %d, want 0", got)
	}
	if _, _, err := svc.Authenticate(ctx, here, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("key in this org: %v, want ErrInvalidKey", err)
	}
	if _, _, err := svc.Authenticate(ctx, there, ""); err != nil {
		t.Fatal(err)
	}
	if got := membershipRole(t, ctx, home, person.ID); got != string(accounts.RoleOwner) {
		t.Fatalf("home role = %s, want owner", got)
	}
}

func TestRemoveMemberRefusesAHigherRole(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	owner, orgID := createOrg(t, ctx, client, "Ada")
	admin := client.Create(factories.User)
	member := client.Create(factories.User)
	addMember(t, ctx, orgID, admin.ID, accounts.RoleAdmin, time.Now())
	addMember(t, ctx, orgID, member.ID, accounts.RoleMember, time.Now())

	if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: admin.ID, Role: accounts.RoleAdmin}, owner.ID); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("admin removes owner: %v, want ErrRoleTooHigh", err)
	}
	if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: member.ID, Role: accounts.RoleMember}, admin.ID); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("member removes admin: %v, want ErrRoleTooHigh", err)
	}
	if got := membershipCount(t, ctx, orgID, owner.ID); got != 1 {
		t.Fatalf("owner memberships = %d, want 1", got)
	}
}

func TestTheLastOwnerCannotRemoveThemselves(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	owner, orgID := createOrg(t, ctx, client, "Ada")

	err := tests.Accounts(t).RemoveMember(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, owner.ID)
	if !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("remove: %v, want ErrLastOwner", err)
	}
	if got := membershipCount(t, ctx, orgID, owner.ID); got != 1 {
		t.Fatalf("memberships = %d, want 1", got)
	}
}

func TestOneOfTwoOwnersCanBeRemovedAndTheirKeysRevoked(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	owner, orgID := createOrg(t, ctx, client, "Ada")
	second := client.Create(factories.User)
	addMember(t, ctx, orgID, second.ID, accounts.RoleOwner, time.Now())
	secret, _, err := svc.CreateKey(ctx, orgID, second.ID, "theirs", nil)
	if err != nil {
		t.Fatal(err)
	}
	kept, _, err := svc.CreateKey(ctx, orgID, owner.ID, "mine", nil)
	if err != nil {
		t.Fatal(err)
	}

	if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, second.ID); err != nil {
		t.Fatal(err)
	}
	if got := membershipCount(t, ctx, orgID, second.ID); got != 0 {
		t.Fatalf("memberships = %d, want 0", got)
	}
	if _, _, err := svc.Authenticate(ctx, secret, ""); !errors.Is(err, accounts.ErrInvalidKey) {
		t.Fatalf("removed owner's key: %v, want ErrInvalidKey", err)
	}
	if _, _, err := svc.Authenticate(ctx, kept, ""); err != nil {
		t.Fatal(err)
	}
}

func TestOrgsReturnsNamesAndRolesOldestFirst(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	user, first := createOrg(t, ctx, client, "First")
	second, err := svc.CreateOrg(ctx, user.ID, "Second")
	if err != nil {
		t.Fatal(err)
	}
	_, third := createOrg(t, ctx, client, "Third")
	addMember(t, ctx, third, user.ID, accounts.RoleAdmin, time.Now())

	rows, err := svc.Orgs(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 ||
		rows[0].ID != first || rows[0].Name != "First" || rows[0].Role != accounts.RoleOwner ||
		rows[1].ID != second || rows[1].Name != "Second" || rows[1].Role != accounts.RoleOwner ||
		rows[2].ID != third || rows[2].Name != "Third" || rows[2].Role != accounts.RoleAdmin {
		t.Fatalf("orgs = %+v", rows)
	}
	if name, err := svc.OrgName(ctx, second); err != nil || name != "Second" {
		t.Fatalf("org name = %q, %v", name, err)
	}

	if err := accounts.InOrg(ctx, first, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "update orgs set deleted_at = ? where id = ?", date.Now(ctx), first)

		return err
	}); err != nil {
		t.Fatal(err)
	}

	rows, err = svc.Orgs(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].ID != second || rows[1].ID != third {
		t.Fatalf("orgs after delete = %+v", rows)
	}
	if _, err := svc.OrgName(ctx, first); err == nil {
		t.Fatal("deleted org still has a name")
	}
}

// Two owners step down at the same moment: one must stay.
func TestConcurrentLastOwnerDemotion(t *testing.T) {
	ctx := tests.Committed(t)
	svc := tests.Accounts(t)
	first, orgID := tests.CommittedOrg(t, ctx)
	user, err := factories.User.Create(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token, _ := invite(t, ctx, orgID, first, accounts.RoleOwner, user.Email, accounts.RoleOwner)
	if _, err := svc.AcceptInvitation(ctx, token, user.ID, user.Email); err != nil {
		t.Fatal(err)
	}

	var running sync.WaitGroup
	errs := make([]error, 2)
	for i, id := range []int64{first, user.ID} {
		running.Go(func() {
			errs[i] = svc.ChangeRole(ctx, orgID, accounts.Actor{UserID: id, Role: accounts.RoleOwner}, id, accounts.RoleAdmin)
		})
	}
	running.Wait()

	if (errs[0] == nil) == (errs[1] == nil) {
		t.Fatalf("demotions = %v, want exactly one to succeed", errs)
	}
	if err := errors.Join(errs...); !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("refused demotion = %v, want ErrLastOwner", err)
	}
}

func orgSnapshot(t *testing.T, ctx context.Context, orgID int64) (string, time.Time) {
	t.Helper()

	type row struct {
		Name      string    `db:"name"`
		UpdatedAt time.Time `db:"updated_at"`
	}
	var got row
	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		rows, err := db.Select[row](ctx, "select name, updated_at from orgs where id = ?", orgID)
		if err != nil {
			return err
		}
		if len(rows) != 1 {
			t.Fatalf("orgs = %d, want 1", len(rows))
		}
		got = rows[0]

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return got.Name, got.UpdatedAt
}

func addMember(t *testing.T, ctx context.Context, orgID, userID int64, role accounts.Role, at time.Time) {
	t.Helper()

	err := accounts.InOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into memberships (org_id, user_id, role, created_at, updated_at) values (?, ?, ?, ?, ?)", orgID, userID, role, at, at)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
