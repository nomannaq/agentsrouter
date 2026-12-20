package accounts

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// AuditAction is one recorded change. The audit_events check allows these values.
type AuditAction string

const (
	AuditOrgCreated          AuditAction = "org.created"
	AuditOrgRenamed          AuditAction = "org.renamed"
	AuditKeyCreated          AuditAction = "key.created"
	AuditKeyRevoked          AuditAction = "key.revoked"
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
	CreatedAt   time.Time
}

type auditEventRow struct {
	ID          int64     `db:"id"`
	Action      string    `db:"action"`
	ActorID     *int64    `db:"actor_user_id"`
	ActorName   *string   `db:"actor_name"`
	TargetID    *int64    `db:"target_id"`
	TargetLabel *string   `db:"target_label"`
	Role        *string   `db:"role"`
	CreatedAt   time.Time `db:"created_at"`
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
					when 'invitation.sent' then invitations.email
					when 'invitation.revoked' then invitations.email
					when 'invitation.accepted' then invitations.email
					when 'invitation.declined' then invitations.email
					when 'member.role_changed' then targets.name
					when 'member.removed' then targets.name
					when 'member.left' then targets.name
					else audit_events.provider_id
				end as target_label,
				audit_events.role,
				audit_events.created_at
			from audit_events
			left join users as actors on actors.id = audit_events.actor_user_id
			left join orgs on orgs.id = audit_events.target_id and audit_events.action = 'org.created'
			left join api_keys on api_keys.id = audit_events.target_id
				and api_keys.org_id = audit_events.org_id
				and audit_events.action in ('key.created', 'key.revoked')
			left join invitations on invitations.id = audit_events.target_id
				and invitations.org_id = audit_events.org_id
				and audit_events.action in ('invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined')
			left join users as targets on targets.id = audit_events.target_id
				and audit_events.action in ('member.role_changed', 'member.removed', 'member.left')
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

	return AuditEvent{
		ID:          row.ID,
		Action:      action,
		ActorID:     row.ActorID,
		ActorName:   row.ActorName,
		TargetID:    row.TargetID,
		TargetLabel: row.TargetLabel,
		Role:        role,
		CreatedAt:   row.CreatedAt,
	}, nil
}

// recordProviderKey inserts one audit row inside the provider key change's transaction.
func recordProviderKey(ctx context.Context, orgID, actorID int64, action AuditAction, keyID int64, providerID string) error {
	_, err := db.Exec(ctx, `
		insert into audit_events (org_id, actor_user_id, action, target_id, provider_id, created_at)
		values (?, ?, ?, ?, ?, ?)`,
		orgID, actorID, string(action), keyID, providerID, date.Now(ctx))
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
