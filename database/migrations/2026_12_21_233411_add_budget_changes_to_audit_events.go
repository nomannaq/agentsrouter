package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addBudgetChangesToAuditEvents(ctx context.Context) error {
	statements := []string{
		"set local lock_timeout = '2s'",
		"alter table audit_events drop constraint audit_events_action_check",
		`alter table audit_events
			add column currency text,
			add column old_limit_micro bigint,
			add column new_limit_micro bigint,
			add constraint audit_events_action_check check (action in (
				'org.created', 'org.renamed', 'key.created', 'key.revoked',
				'invitation.sent', 'invitation.revoked', 'invitation.accepted', 'invitation.declined',
				'member.role_changed', 'member.removed', 'member.left',
				'provider_key.created', 'provider_key.replaced', 'provider_key.disabled',
				'provider_key.enabled', 'provider_key.deleted',
				'budget.set', 'budget.removed'
			)),
			add constraint audit_events_budget_check check (case
				when action = 'budget.set' then currency is not null and new_limit_micro is not null
				when action = 'budget.removed' then currency is not null and old_limit_micro is not null and new_limit_micro is null
				else currency is null and old_limit_micro is null and new_limit_micro is null
			end),
			add constraint audit_events_currency_check check (currency in ('USD', 'EUR'))`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
