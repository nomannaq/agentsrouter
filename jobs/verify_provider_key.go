package jobs

import (
	"context"
	"time"

	"go.laravel.com/queue"

	"app/services"
)

// VerifyProviderKey asks the provider whether a newly saved or re-enabled key
// works. Losing it leaves the key unverified, which is still usable; running
// it twice asks again only while the key is unverified.
type VerifyProviderKey struct {
	OrgID         int64
	ProviderKeyID int64
}

func (VerifyProviderKey) JobName() string { return "provider-keys.verify" }

func (VerifyProviderKey) JobOptions() queue.Options {
	// Retries are for calls that didn't complete; an inconclusive answer succeeds.
	return queue.Options{Tries: 3, Backoff: []time.Duration{30 * time.Second, 2 * time.Minute}, Timeout: 30 * time.Second}
}

func (j VerifyProviderKey) Handle(ctx context.Context) error {
	svc := services.From(ctx)
	return svc.Accounts.VerifyProviderKey(ctx, j.OrgID, j.ProviderKeyID, svc.Relay.CheckKey)
}
