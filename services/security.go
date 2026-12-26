package services

import (
	"context"
	"log/slog"
	"time"

	"app/internal/relay"
	"app/internal/security"
)

// settingsTimeout is how long a call waits for the org's settings.
const settingsTimeout = 2 * time.Second

// RelayScreener adapts security to the relay's screener port.
func RelayScreener(s *security.Service) relay.Screener {
	return relayScreener{security: s}
}

type relayScreener struct {
	security *security.Service
}

func (s relayScreener) Screen(ctx context.Context, orgID int64, contentType string, body []byte) relay.Screening {
	settingsCtx, cancel := context.WithTimeout(ctx, settingsTimeout)
	on, err := s.security.RemovesSecrets(settingsCtx, orgID)
	cancel()
	if err != nil {
		slog.WarnContext(ctx, "read guard settings, so secrets are removed", "org_id", orgID, "error", err)
		on = true
	}
	if !on {
		return relay.Screening{Body: body, Secrets: relay.SecretsUnchecked}
	}

	result := s.security.Clean(ctx, contentType, body)
	screening := relay.Screening{Body: result.Body, Changed: result.Changed, Secrets: secretStatus(result.Status)}
	for _, f := range result.Findings {
		screening.Findings = append(screening.Findings, relay.Finding{
			Rule: f.Rule, Confidence: string(f.Confidence), Place: f.Place, Removed: f.Removed,
		})
	}

	return screening
}

func secretStatus(status security.Status) relay.SecretStatus {
	switch status {
	case security.StatusClean:
		return relay.SecretsClean
	case security.StatusRedacted:
		return relay.SecretsRedacted
	case security.StatusUnchecked:
		return relay.SecretsUnchecked
	default:
		return relay.SecretsUnchecked
	}
}
