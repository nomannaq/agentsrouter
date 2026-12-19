package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addDeclinedToInvitations lets an invitee decline: a final invitation state,
// and its audit action.
func addDeclinedToInvitations(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"alter table invitations drop constraint invitations_state_check",
		"alter table invitations add constraint invitations_state_check check (state in ('pending', 'accepted', 'declined', 'revoked', 'expired'))",
		"alter table audit_events drop constraint audit_events_action_check",
		"alter table audit_events add constraint audit_events_action_check check (action in ('org.created', 'org.renamed', 'key.created', 'key.revoked', 'invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined', 'member.role_changed', 'member.removed', 'member.left'))",
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
