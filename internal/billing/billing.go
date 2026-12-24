// Package billing holds budgets: monthly spending limits for a workspace and
// for each API key. A call reserves its maximum price before it is sent and
// settles the real price after, so calls running at once can't pass a limit
// together. Balance, ledger and top-ups come later.
package billing

import (
	"time"

	"go.laravel.com/date"

	"app/internal/accounts"
)

// Service is the billing domain. Only it reads and writes budgets,
// budget_usage and reservations.
type Service struct {
	accounts *accounts.Service
}

// New returns a billing service that records budget changes in the audit log
// kept by accounts.
func New(accounts *accounts.Service) *Service {
	return &Service{accounts: accounts}
}

// periodStart is the first day of t's month in UTC. The server's own time zone
// must not decide when a budget resets.
func periodStart(t time.Time) date.Date {
	return date.Of(date.FirstOfMonth(t.UTC()))
}

// MonthStart is when the month that budgets count began.
func MonthStart(now time.Time) time.Time {
	return periodStart(now).In(time.UTC)
}

// resetsAt is when the month that starts on period ends: midnight UTC on the
// first of the next month.
func resetsAt(period date.Date) time.Time {
	return period.AddMonths(1).In(time.UTC)
}
