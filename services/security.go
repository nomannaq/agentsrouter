package services

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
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

func (s relayScreener) Screen(ctx context.Context, orgID int64, header http.Header, body []byte) relay.Screening {
	settingsCtx, cancel := context.WithTimeout(ctx, settingsTimeout)
	on, err := s.security.RemovesSecrets(settingsCtx, orgID)
	cancel()
	if err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "read guard settings, so secrets are removed", "org_id", orgID, "error", err)
	}
	if err == nil && !on {
		return relay.Screening{Body: body, Secrets: relay.SecretsUnchecked}
	}

	result := s.security.Clean(ctx, header.Get("Content-Type"), body)
	headers := s.security.CleanHeader(ctx, header)
	screening := relay.Screening{Body: result.Body, Changed: result.Changed, Secrets: secretStatus(worst(result.Status, headers.Status))}
	for _, f := range slices.Concat(result.Findings, headers.Findings) {
		screening.Findings = append(screening.Findings, relay.Finding{
			Rule: f.Rule, Confidence: string(f.Confidence), Place: f.Place, Removed: f.Removed,
		})
	}

	return screening
}

// worst is the status of a result whose parts have these two.
func worst(a, b security.Status) security.Status {
	for _, status := range []security.Status{security.StatusUnchecked, security.StatusRedacted} {
		if a == status || b == status {
			return status
		}
	}

	return security.StatusClean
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
