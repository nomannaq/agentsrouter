package accounts

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/internal/money"
)

// AuditAction is one recorded change. The audit_events check allows these values.
type AuditAction string

const (
	AuditOrgCreated          AuditAction = "org.created"
	AuditOrgRenamed          AuditAction = "org.renamed"
	AuditKeyCreated          AuditAction = "key.created"
	AuditKeyRevoked          AuditAction = "key.revoked"
	AuditKeyDisabled         AuditAction = "key.disabled"
	AuditKeyEnabled          AuditAction = "key.enabled"
	AuditKeyToolsChanged     AuditAction = "key.tools_changed"
	AuditKeyAddressesChanged AuditAction = "key.addresses_changed"
	AuditKeySitesChanged     AuditAction = "key.sites_changed"
	AuditSendingOutAllowed   AuditAction = "key.sending_out_allowed"
	AuditAppConnected        AuditAction = "app.connected"
	AuditAppDisconnected     AuditAction = "app.disconnected"
	AuditInvitationSent      AuditAction = "invitation.sent"
	AuditInvitationRevoked   AuditAction = "invitation.revoked"
	AuditInvitationAccepted  AuditAction = "invitation.accepted"
	AuditInvitationDeclined  AuditAction = "invitation.declined"
	AuditMemberRoleChanged   AuditAction = "member.role_changed"
	AuditMemberRemoved       AuditAction = "member.removed"
	AuditMemberLeft          AuditAction = "member.left"
	AuditProviderKeyCreated  AuditAction = "provider_key.created"
	AuditProviderKeyReplaced AuditAction = "provider_key.replaced"
	AuditProviderKeyDisabled AuditAction = "provider_key.disabled"
	AuditProviderKeyEnabled  AuditAction = "provider_key.enabled"
	AuditProviderKeyDeleted  AuditAction = "provider_key.deleted"
	AuditBudgetSet           AuditAction = "budget.set"
	AuditBudgetRemoved       AuditAction = "budget.removed"
	AuditAccountLinked       AuditAction = "account.linked"
	AuditAccountUnlinked     AuditAction = "account.unlinked"
	AuditSecretRemovalOn     AuditAction = "secret_removal.enabled"
	AuditSecretRemovalOff    AuditAction = "secret_removal.disabled"
	AuditSecretRefusalOn     AuditAction = "secret_refusal.enabled"
	AuditSecretRefusalOff    AuditAction = "secret_refusal.disabled"
	AuditInjectionWarningOn  AuditAction = "injection_warning.enabled"
	AuditInjectionWarningOff AuditAction = "injection_warning.disabled"
)

// ParseAuditAction checks an action read from outside the program.
func ParseAuditAction(s string) (AuditAction, error) {
	switch AuditAction(s) {
	case AuditOrgCreated:
		return AuditOrgCreated, nil
	case AuditOrgRenamed:
		return AuditOrgRenamed, nil
	case AuditKeyCreated:
		return AuditKeyCreated, nil
	case AuditKeyRevoked:
		return AuditKeyRevoked, nil
	case AuditKeyDisabled:
		return AuditKeyDisabled, nil
	case AuditKeyEnabled:
		return AuditKeyEnabled, nil
	case AuditKeyToolsChanged:
		return AuditKeyToolsChanged, nil
	case AuditKeyAddressesChanged:
		return AuditKeyAddressesChanged, nil
	case AuditKeySitesChanged:
		return AuditKeySitesChanged, nil
	case AuditSendingOutAllowed:
		return AuditSendingOutAllowed, nil
	case AuditAppConnected:
		return AuditAppConnected, nil
	case AuditAppDisconnected:
		return AuditAppDisconnected, nil
	case AuditInvitationSent:
		return AuditInvitationSent, nil
	case AuditInvitationRevoked:
		return AuditInvitationRevoked, nil
	case AuditInvitationAccepted:
		return AuditInvitationAccepted, nil
	case AuditInvitationDeclined:
		return AuditInvitationDeclined, nil
	case AuditMemberRoleChanged:
		return AuditMemberRoleChanged, nil
	case AuditMemberRemoved:
		return AuditMemberRemoved, nil
	case AuditMemberLeft:
		return AuditMemberLeft, nil
	case AuditProviderKeyCreated:
		return AuditProviderKeyCreated, nil
	case AuditProviderKeyReplaced:
		return AuditProviderKeyReplaced, nil
	case AuditProviderKeyDisabled:
		return AuditProviderKeyDisabled, nil
	case AuditProviderKeyEnabled:
		return AuditProviderKeyEnabled, nil
	case AuditProviderKeyDeleted:
		return AuditProviderKeyDeleted, nil
	case AuditBudgetSet:
		return AuditBudgetSet, nil
	case AuditBudgetRemoved:
		return AuditBudgetRemoved, nil
	case AuditAccountLinked:
		return AuditAccountLinked, nil
	case AuditAccountUnlinked:
		return AuditAccountUnlinked, nil
	case AuditSecretRemovalOn:
		return AuditSecretRemovalOn, nil
	case AuditSecretRemovalOff:
		return AuditSecretRemovalOff, nil
	case AuditSecretRefusalOn:
		return AuditSecretRefusalOn, nil
	case AuditSecretRefusalOff:
		return AuditSecretRefusalOff, nil
	case AuditInjectionWarningOn:
		return AuditInjectionWarningOn, nil
	case AuditInjectionWarningOff:
		return AuditInjectionWarningOff, nil
	default:
		return "", fmt.Errorf("accounts: parse audit action: %q", s)
	}
}

// AuditEvent is one row of the audit log as shown. Names are joined at read time.
type AuditEvent struct {
	ID          int64
	Action      AuditAction
	ActorID     *int64
	ActorName   *string
	TargetID    *int64
	TargetLabel *string
	Role        *Role
	// OwnerName is whose linked account was changed, when that isn't the actor's own.
	OwnerName *string
	// Budget is set for budget changes only.
	Budget *BudgetChange
	// List is set when a key's tools, addresses or sites changed. Older events don't have it.
	List      *ListChange
	CreatedAt time.Time
}

// ListChange is what a key was limited to before and after a change, in tool
// categories, addresses or sites. Nil means no limit.
type ListChange struct {
	Before, After []string
}

// BudgetChange is a monthly limit before and after a change. OldLimit is nil
// when there was no limit, and NewLimit when it was removed.
type BudgetChange struct {
	// APIKeyID is 0 for the workspace's budget.
	APIKeyID           int64
	Currency           money.Currency
	OldLimit, NewLimit *money.Micro
}

type auditEventRow struct {
	ID          int64     `db:"id"`
	Action      string    `db:"action"`
	ActorID     *int64    `db:"actor_user_id"`
	ActorName   *string   `db:"actor_name"`
	TargetID    *int64    `db:"target_id"`
	TargetLabel *string   `db:"target_label"`
	Role        *string   `db:"role"`
	OwnerName   *string   `db:"owner_name"`
	CreatedAt   time.Time `db:"created_at"`

	Currency *string      `db:"currency"`
	OldLimit *money.Micro `db:"old_limit_micro"`
	NewLimit *money.Micro `db:"new_limit_micro"`

	OldList []string `db:"old_list"`
	NewList []string `db:"new_list"`
}

// AuditEvents returns this org's newest events.
// ponytail: latest 100 only, add cursor pagination when someone needs older events.
func (s *Service) AuditEvents(ctx context.Context, orgID int64) ([]AuditEvent, error) {
	var rows []AuditEvent
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		scanned, err := db.Select[auditEventRow](ctx, `
			select audit_events.id,
				audit_events.action,
				audit_events.actor_user_id,
				actors.name as actor_name,
				audit_events.target_id,
				case audit_events.action
					when 'org.created' then orgs.name
					when 'key.created' then api_keys.name
					when 'key.revoked' then api_keys.name
					when 'key.disabled' then api_keys.name
					when 'key.enabled' then api_keys.name
					when 'key.tools_changed' then api_keys.name
					when 'key.addresses_changed' then api_keys.name
					when 'key.sites_changed' then api_keys.name
					when 'key.sending_out_allowed' then api_keys.name
					when 'app.connected' then api_keys.name
					when 'app.disconnected' then api_keys.name
					when 'invitation.sent' then invitations.email
					when 'invitation.revoked' then invitations.email
					when 'invitation.accepted' then invitations.email
					when 'invitation.declined' then invitations.email
					when 'member.role_changed' then targets.name
					when 'member.removed' then targets.name
					when 'member.left' then targets.name
					when 'budget.set' then api_keys.name
					when 'budget.removed' then api_keys.name
					else audit_events.provider_id
				end as target_label,
				audit_events.role,
				case when audit_events.action like 'account.%' and audit_events.target_id is distinct from audit_events.actor_user_id
					then targets.name end as owner_name,
				audit_events.currency,
				audit_events.old_limit_micro,
				audit_events.new_limit_micro,
				audit_events.old_list,
				audit_events.new_list,
				audit_events.created_at
			from audit_events
			left join users as actors on actors.id = audit_events.actor_user_id
			left join orgs on orgs.id = audit_events.target_id and audit_events.action = 'org.created'
			left join api_keys on api_keys.id = audit_events.target_id
				and api_keys.org_id = audit_events.org_id
				and audit_events.action in ('key.created', 'key.revoked', 'key.disabled', 'key.enabled',
					'key.tools_changed', 'key.addresses_changed', 'key.sites_changed', 'key.sending_out_allowed',
					'app.connected', 'app.disconnected', 'budget.set', 'budget.removed')
			left join invitations on invitations.id = audit_events.target_id
				and invitations.org_id = audit_events.org_id
				and audit_events.action in ('invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined')
			left join users as targets on targets.id = audit_events.target_id
				and audit_events.action in ('member.role_changed', 'member.removed', 'member.left', 'account.linked', 'account.unlinked')
			where audit_events.org_id = ?
			order by audit_events.created_at desc, audit_events.id desc
			limit 100`, orgID)
		if err != nil {
			return err
		}

		rows = make([]AuditEvent, 0, len(scanned))
		for _, row := range scanned {
			event, err := auditEventFrom(row)
			if err != nil {
				return err
			}
			rows = append(rows, event)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("accounts: audit events: %w", err)
	}
	if rows == nil {
		return []AuditEvent{}, nil
	}

	return rows, nil
}

func auditEventFrom(row auditEventRow) (AuditEvent, error) {
	action, err := ParseAuditAction(row.Action)
	if err != nil {
		return AuditEvent{}, err
	}

	var role *Role
	if row.Role != nil {
		parsed, err := ParseRole(*row.Role)
		if err != nil {
			return AuditEvent{}, err
		}
		role = &parsed
	}

	var budget *BudgetChange
	if row.Currency != nil {
		currency, err := money.ParseCurrency(*row.Currency)
		if err != nil {
			return AuditEvent{}, err
		}
		budget = &BudgetChange{Currency: currency, OldLimit: row.OldLimit, NewLimit: row.NewLimit}
		if row.TargetID != nil {
			budget.APIKeyID = *row.TargetID
		}
	}

	var list *ListChange
	if row.OldList != nil || row.NewList != nil {
		list = &ListChange{Before: row.OldList, After: row.NewList}
	}

	return AuditEvent{
		ID:          row.ID,
		Action:      action,
		ActorID:     row.ActorID,
		ActorName:   row.ActorName,
		TargetID:    row.TargetID,
		TargetLabel: row.TargetLabel,
		Role:        role,
		OwnerName:   row.OwnerName,
		Budget:      budget,
		List:        list,
		CreatedAt:   row.CreatedAt,
	}, nil
}

// RecordBudgetChange inserts one audit row for billing. Billing calls it inside
// the change's transaction, so neither exists without the other.
func (s *Service) RecordBudgetChange(ctx context.Context, orgID, actorID int64, change BudgetChange) error {
	action := AuditBudgetSet
	if change.NewLimit == nil {
		action = AuditBudgetRemoved
	}
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `
			insert into audit_events (
				org_id, actor_user_id, action, target_id, currency, old_limit_micro, new_limit_micro, created_at
			) values (?, ?, ?, nullif(?, 0), ?, ?, ?, ?)`,
			orgID, actorID, string(action), change.APIKeyID, change.Currency, change.OldLimit, change.NewLimit, date.Now(ctx))
		return err
	})
	if err != nil {
		return fmt.Errorf("accounts: record budget change: %w", err)
	}

	return nil
}

// RecordSecretRemoval inserts one audit row for security, which calls it inside
// the change's transaction.
func (s *Service) RecordSecretRemoval(ctx context.Context, orgID, actorID int64, on bool) error {
	if on {
		return s.recordSetting(ctx, orgID, actorID, AuditSecretRemovalOn)
	}

	return s.recordSetting(ctx, orgID, actorID, AuditSecretRemovalOff)
}

// RecordSecretRefusal does the same for refusing calls with a secret in their input.
func (s *Service) RecordSecretRefusal(ctx context.Context, orgID, actorID int64, on bool) error {
	if on {
		return s.recordSetting(ctx, orgID, actorID, AuditSecretRefusalOn)
	}

	return s.recordSetting(ctx, orgID, actorID, AuditSecretRefusalOff)
}

// RecordInjectionWarning does the same for the warnings about instructions in results.
func (s *Service) RecordInjectionWarning(ctx context.Context, orgID, actorID int64, on bool) error {
	if on {
		return s.recordSetting(ctx, orgID, actorID, AuditInjectionWarningOn)
	}

	return s.recordSetting(ctx, orgID, actorID, AuditInjectionWarningOff)
}

func (s *Service) recordSetting(ctx context.Context, orgID, actorID int64, action AuditAction) error {
	err := inOrg(ctx, orgID, func(ctx context.Context) error {
		_, err := db.Exec(ctx, "insert into audit_events (org_id, actor_user_id, action, created_at) values (?, ?, ?, ?)",
			orgID, actorID, string(action), date.Now(ctx))
		return err
	})
	if err != nil {
		return fmt.Errorf("accounts: record %s: %w", action, err)
	}

	return nil
}

// recordProvider inserts one audit row inside the transaction that changes a
// provider key or a linked account. The target is the key, or the account's owner.
func recordProvider(ctx context.Context, orgID, actorID int64, action AuditAction, targetID int64, providerID string) error {
	_, err := db.Exec(ctx, `
		insert into audit_events (org_id, actor_user_id, action, target_id, provider_id, created_at)
		values (?, ?, ?, ?, ?, ?)`,
		orgID, actorID, string(action), targetID, providerID, date.Now(ctx))
	return err
}

// recordList inserts one audit row for a key's tools, addresses or sites, unless
// they stayed the same. Both lists are sorted.
func recordList(ctx context.Context, orgID, actorID int64, action AuditAction, keyID int64, before, after []string) error {
	if slices.Equal(before, after) {
		return nil
	}
	_, err := db.Exec(ctx, `
		insert into audit_events (org_id, actor_user_id, action, target_id, old_list, new_list, created_at)
		values (?, ?, ?, ?, ?, ?, ?)`,
		orgID, actorID, string(action), keyID, before, after, date.Now(ctx))
	return err
}

// record inserts one audit row. An empty role is stored as null.
// The caller runs it inside the same inOrg transaction as the change.
func record(ctx context.Context, orgID int64, actorID *int64, action AuditAction, targetID int64, role Role) error {
	var storedRole *string
	if role != "" {
		value := string(role)
		storedRole = &value
	}

	_, err := db.Exec(ctx, `
		insert into audit_events (org_id, actor_user_id, action, target_id, role, created_at)
		values (?, ?, ?, ?, ?, ?)`,
		orgID, actorID, string(action), targetID, storedRole, date.Now(ctx))

	return err
}
