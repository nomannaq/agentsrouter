package accounts_test

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/internal/accounts"
	"app/tests"
)

func TestParseAuditAction(t *testing.T) {
	for _, action := range auditActions() {
		got, err := accounts.ParseAuditAction(string(action))
		if err != nil || got != action {
			t.Fatalf("parse %s: %v, %s", action, err, got)
		}
	}
	if _, err := accounts.ParseAuditAction("org.deleted"); err == nil {
		t.Fatal("parse org.deleted: want an error")
	}
}

func TestEachChangeRecordsOneEvent(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)

	t.Run("org", func(t *testing.T) {
		owner, orgID := createOrg(t, ctx, client, "Ada")
		event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditOrgCreated)
		wantEvent(t, event, accounts.AuditOrgCreated, owner.ID, orgID, "")
		wantLabel(t, event.ActorName, owner.Name)
		wantLabel(t, event.TargetLabel, "Ada")
	})

	t.Run("key", func(t *testing.T) {
		owner, orgID := createOrg(t, ctx, client, "Ada")
		_, id, err := svc.CreateKey(ctx, orgID, owner.ID, "deploy", nil)
		if err != nil {
			t.Fatal(err)
		}
		event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditKeyCreated)
		wantEvent(t, event, accounts.AuditKeyCreated, owner.ID, id, "")
		wantLabel(t, event.TargetLabel, "deploy")

		if err := svc.RevokeKey(ctx, orgID, owner.ID, id); err != nil {
			t.Fatal(err)
		}
		revoked := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditKeyRevoked)
		wantEvent(t, revoked, accounts.AuditKeyRevoked, owner.ID, id, "")
		wantLabel(t, revoked.TargetLabel, "deploy")

		if err := svc.RevokeKey(ctx, orgID, owner.ID, id); err != nil {
			t.Fatal(err)
		}
		if n := countAction(auditEvents(t, ctx, orgID), accounts.AuditKeyRevoked); n != 1 {
			t.Fatalf("key.revoked after a second revoke = %d, want 1", n)
		}
	})

	t.Run("revoke invitation", func(t *testing.T) {
		owner, orgID := createOrg(t, ctx, client, "Ada")
		_, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, "guest@example.com", accounts.RoleMember)

		sent := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditInvitationSent)
		wantEvent(t, sent, accounts.AuditInvitationSent, owner.ID, id, accounts.RoleMember)
		wantLabel(t, sent.TargetLabel, "guest@example.com")

		if err := svc.RevokeInvitation(ctx, orgID, owner.ID, id); err != nil {
			t.Fatal(err)
		}
		revoked := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditInvitationRevoked)
		wantEvent(t, revoked, accounts.AuditInvitationRevoked, owner.ID, id, "")

		if err := svc.RevokeInvitation(ctx, orgID, owner.ID, id); err != nil {
			t.Fatal(err)
		}
		if n := countAction(auditEvents(t, ctx, orgID), accounts.AuditInvitationRevoked); n != 1 {
			t.Fatalf("invitation.revoked after a second revoke = %d, want 1", n)
		}
	})

	t.Run("accept invitation", func(t *testing.T) {
		owner, orgID := createOrg(t, ctx, client, "Ada")
		invitee := client.Create(factories.User)
		token, id := invite(t, ctx, orgID, owner.ID, accounts.RoleOwner, invitee.Email, accounts.RoleAdmin)

		if _, err := svc.AcceptInvitation(ctx, token, invitee.ID, invitee.Email); err != nil {
			t.Fatal(err)
		}
		accepted := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditInvitationAccepted)
		wantEvent(t, accepted, accounts.AuditInvitationAccepted, invitee.ID, id, accounts.RoleAdmin)
		wantLabel(t, accepted.TargetLabel, invitee.Email)

		if _, err := svc.AcceptInvitation(ctx, token, invitee.ID, invitee.Email); err != nil {
			t.Fatal(err)
		}
		if n := countAction(auditEvents(t, ctx, orgID), accounts.AuditInvitationAccepted); n != 1 {
			t.Fatalf("invitation.accepted after accepting again = %d, want 1", n)
		}
	})

	t.Run("role", func(t *testing.T) {
		owner, orgID := createOrg(t, ctx, client, "Ada")
		person := client.Create(factories.User)
		addMember(t, ctx, orgID, person.ID, accounts.RoleMember, time.Now())

		if err := svc.ChangeRole(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, person.ID, accounts.RoleAdmin); err != nil {
			t.Fatal(err)
		}
		event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditMemberRoleChanged)
		wantEvent(t, event, accounts.AuditMemberRoleChanged, owner.ID, person.ID, accounts.RoleAdmin)
		wantLabel(t, event.ActorName, owner.Name)
		wantLabel(t, event.TargetLabel, person.Name)
	})

	t.Run("removed", func(t *testing.T) {
		owner, orgID := createOrg(t, ctx, client, "Ada")
		person := client.Create(factories.User)
		addMember(t, ctx, orgID, person.ID, accounts.RoleMember, time.Now())

		if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, person.ID); err != nil {
			t.Fatal(err)
		}
		event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditMemberRemoved)
		wantEvent(t, event, accounts.AuditMemberRemoved, owner.ID, person.ID, "")
		wantLabel(t, event.TargetLabel, person.Name)
	})

	t.Run("left", func(t *testing.T) {
		_, orgID := createOrg(t, ctx, client, "Ada")
		second := client.Create(factories.User)
		addMember(t, ctx, orgID, second.ID, accounts.RoleOwner, time.Now())

		if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: second.ID, Role: accounts.RoleOwner}, second.ID); err != nil {
			t.Fatal(err)
		}
		event := findEvent(t, auditEvents(t, ctx, orgID), accounts.AuditMemberLeft)
		wantEvent(t, event, accounts.AuditMemberLeft, second.ID, second.ID, "")
		wantLabel(t, event.ActorName, second.Name)
	})
}

func TestARefusedChangeRecordsNothing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	owner, orgID := createOrg(t, ctx, client, "Ada")
	before := len(auditEvents(t, ctx, orgID))

	if _, _, err := svc.Invite(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleAdmin}, "new@example.com", accounts.RoleOwner); !errors.Is(err, accounts.ErrRoleTooHigh) {
		t.Fatalf("invite: %v, want ErrRoleTooHigh", err)
	}
	if err := svc.ChangeRole(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, owner.ID, accounts.RoleAdmin); !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("change role: %v, want ErrLastOwner", err)
	}
	if err := svc.RemoveMember(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, owner.ID); !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("remove: %v, want ErrLastOwner", err)
	}
	if got := len(auditEvents(t, ctx, orgID)); got != before {
		t.Fatalf("events = %d, want %d", got, before)
	}
}

func TestChangingToTheSameRoleRecordsNothing(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	owner, orgID := createOrg(t, ctx, client, "Ada")
	person := client.Create(factories.User)
	addMember(t, ctx, orgID, person.ID, accounts.RoleMember, time.Now())
	before := len(auditEvents(t, ctx, orgID))

	err := svc.ChangeRole(ctx, orgID, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, person.ID, accounts.RoleMember)
	if err != nil {
		t.Fatal(err)
	}
	if got := membershipRole(t, ctx, orgID, person.ID); got != string(accounts.RoleMember) {
		t.Fatalf("role = %s, want %s", got, accounts.RoleMember)
	}
	if got := len(auditEvents(t, ctx, orgID)); got != before {
		t.Fatalf("events = %d, want %d", got, before)
	}
}

func TestAuditEventsAreThisOrgsNewestWithLabels(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	svc := tests.Accounts(t)
	owner, orgA := createOrg(t, ctx, client, "Ada")
	other, orgB := createOrg(t, ctx, client, "Bea")
	if _, _, err := svc.CreateKey(ctx, orgB, other.ID, "elsewhere", nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CreateKey(ctx, orgA, owner.ID, "deploy", nil); err != nil {
		t.Fatal(err)
	}
	person := client.Create(factories.User)
	addMember(t, ctx, orgA, person.ID, accounts.RoleMember, time.Now())
	if err := svc.ChangeRole(ctx, orgA, accounts.Actor{UserID: owner.ID, Role: accounts.RoleOwner}, person.ID, accounts.RoleAdmin); err != nil {
		t.Fatal(err)
	}

	rows := auditEvents(t, ctx, orgA)
	if rows[0].Action != accounts.AuditMemberRoleChanged {
		t.Fatalf("newest action = %s, want member.role_changed", rows[0].Action)
	}
	for i := 1; i < len(rows); i++ {
		prev, cur := rows[i-1], rows[i]
		if prev.CreatedAt.Before(cur.CreatedAt) || (prev.CreatedAt.Equal(cur.CreatedAt) && prev.ID < cur.ID) {
			t.Fatalf("event %d is newer than event %d", cur.ID, prev.ID)
		}
	}
	for _, row := range rows {
		if row.TargetLabel != nil && *row.TargetLabel == "elsewhere" {
			t.Fatal("org B's key is in org A's log")
		}
	}
	wantLabel(t, findEvent(t, rows, accounts.AuditKeyCreated).TargetLabel, "deploy")

	otherRows := auditEvents(t, ctx, orgB)
	wantLabel(t, findEvent(t, otherRows, accounts.AuditKeyCreated).TargetLabel, "elsewhere")
	for _, row := range otherRows {
		if row.TargetLabel != nil && *row.TargetLabel == "deploy" {
			t.Fatal("org A's key is in org B's log")
		}
	}

	if _, err := db.Exec(ctx, "delete from users where id = ?", person.ID); err != nil {
		t.Fatal(err)
	}
	changed := findEvent(t, auditEvents(t, ctx, orgA), accounts.AuditMemberRoleChanged)
	if changed.TargetLabel != nil {
		t.Fatalf("target label = %q, want nil", *changed.TargetLabel)
	}
	wantLabel(t, changed.ActorName, owner.Name)

	if _, err := db.Exec(ctx, "delete from users where id = ?", owner.ID); err != nil {
		t.Fatal(err)
	}
	created := findEvent(t, auditEvents(t, ctx, orgA), accounts.AuditKeyCreated)
	if created.ActorName != nil {
		t.Fatalf("actor name = %q, want nil", *created.ActorName)
	}
	wantLabel(t, created.TargetLabel, "deploy")
}

func TestTheAppCannotChangeAuditEvents(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	refused := func(statement string) {
		t.Helper()
		err := db.Transaction(ctx, func(ctx context.Context) error {
			_, err := db.Exec(ctx, statement)
			return err
		})
		var queryErr *db.QueryError
		if !errors.As(err, &queryErr) || queryErr.Code != "42501" {
			t.Fatalf("%s: %v, want SQLSTATE 42501", statement, err)
		}
	}
	refused("update audit_events set action = action")
	refused("delete from audit_events")
}

func TestAuditActionCheckMatchesGo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	def, err := db.SelectOne[string](ctx, "select pg_get_constraintdef(oid) from pg_constraint where conname = 'audit_events_action_check'")
	if err != nil {
		t.Fatal(err)
	}

	got := quoted(def)
	want := auditActions()
	if len(got) != len(want) {
		t.Fatalf("check %s has %d values, want %d", def, len(got), len(want))
	}
	for _, action := range want {
		if !got[string(action)] {
			t.Errorf("check %s does not name %s", def, action)
		}
	}

	providerDef, err := db.SelectOne[string](ctx, "select pg_get_constraintdef(oid) from pg_constraint where conname = 'audit_events_provider_id_check'")
	if err != nil {
		t.Fatal(err)
	}
	if patterns := quoted(providerDef); !patterns["provider_key.%"] || !patterns["account.%"] || len(patterns) != 2 {
		t.Fatalf("provider ID check %s must apply only to provider keys and linked accounts", providerDef)
	}

	roleDef, err := db.SelectOne[string](ctx, "select pg_get_constraintdef(oid) from pg_constraint where conname = 'audit_events_role_check'")
	if err != nil {
		t.Fatal(err)
	}
	memberDef, err := db.SelectOne[string](ctx, "select pg_get_constraintdef(oid) from pg_constraint where conname = 'memberships_role_check'")
	if err != nil {
		t.Fatal(err)
	}
	if !sameSet(quoted(roleDef), quoted(memberDef)) {
		t.Fatalf("audit role check %s, memberships %s", roleDef, memberDef)
	}
}

func auditEvents(t *testing.T, ctx context.Context, orgID int64) []accounts.AuditEvent {
	t.Helper()

	rows, err := tests.Accounts(t).AuditEvents(ctx, orgID)
	if err != nil {
		t.Fatal(err)
	}

	return rows
}

func findEvent(t *testing.T, rows []accounts.AuditEvent, action accounts.AuditAction) accounts.AuditEvent {
	t.Helper()

	var found *accounts.AuditEvent
	for i := range rows {
		if rows[i].Action != action {
			continue
		}
		if found != nil {
			t.Fatalf("%s recorded more than once", action)
		}
		found = &rows[i]
	}
	if found == nil {
		t.Fatalf("%s was not recorded", action)
	}

	return *found
}

func countAction(rows []accounts.AuditEvent, action accounts.AuditAction) int {
	n := 0
	for _, row := range rows {
		if row.Action == action {
			n++
		}
	}

	return n
}

func wantEvent(t *testing.T, event accounts.AuditEvent, action accounts.AuditAction, actorID, targetID int64, role accounts.Role) {
	t.Helper()

	if event.Action != action {
		t.Fatalf("action = %s, want %s", event.Action, action)
	}
	if event.ActorID == nil || *event.ActorID != actorID {
		t.Fatalf("actor = %v, want %d", event.ActorID, actorID)
	}
	if event.TargetID == nil || *event.TargetID != targetID {
		t.Fatalf("target = %v, want %d", event.TargetID, targetID)
	}
	if role == "" {
		if event.Role != nil {
			t.Fatalf("role = %s, want none", *event.Role)
		}

		return
	}
	if event.Role == nil || *event.Role != role {
		t.Fatalf("role = %v, want %s", event.Role, role)
	}
}

func wantLabel(t *testing.T, got *string, want string) {
	t.Helper()

	if got == nil || *got != want {
		t.Fatalf("label = %v, want %s", got, want)
	}
}

func auditActions() []accounts.AuditAction {
	return []accounts.AuditAction{
		accounts.AuditOrgCreated,
		accounts.AuditOrgRenamed,
		accounts.AuditKeyCreated,
		accounts.AuditKeyRevoked,
		accounts.AuditKeyDisabled,
		accounts.AuditKeyEnabled,
		accounts.AuditKeyToolsChanged,
		accounts.AuditKeyAddressesChanged,
		accounts.AuditKeySitesChanged,
		accounts.AuditSendingOutAllowed,
		accounts.AuditAppConnected,
		accounts.AuditAppDisconnected,
		accounts.AuditInvitationSent,
		accounts.AuditInvitationRevoked,
		accounts.AuditInvitationAccepted,
		accounts.AuditInvitationDeclined,
		accounts.AuditMemberRoleChanged,
		accounts.AuditMemberRemoved,
		accounts.AuditMemberLeft,
		accounts.AuditProviderKeyCreated,
		accounts.AuditProviderKeyReplaced,
		accounts.AuditProviderKeyDisabled,
		accounts.AuditProviderKeyEnabled,
		accounts.AuditProviderKeyDeleted, accounts.AuditBudgetSet, accounts.AuditBudgetRemoved,
		accounts.AuditAccountLinked, accounts.AuditAccountUnlinked,
		accounts.AuditSecretRemovalOn, accounts.AuditSecretRemovalOff, accounts.AuditSecretRefusalOn, accounts.AuditSecretRefusalOff,
		accounts.AuditInjectionWarningOn, accounts.AuditInjectionWarningOff,
	}
}

func quoted(def string) map[string]bool {
	got := map[string]bool{}
	for _, match := range regexp.MustCompile(`'([^']*)'`).FindAllStringSubmatch(def, -1) {
		got[match[1]] = true
	}

	return got
}

func sameSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for value := range a {
		if !b[value] {
			return false
		}
	}

	return true
}
