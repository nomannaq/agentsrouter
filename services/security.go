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
	settings, err := s.security.Settings(settingsCtx, orgID)
	cancel()
	if err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "read guard settings, so everything is on", "org_id", orgID, "error", err)
	}

	screening := relay.Screening{Body: body, Secrets: relay.SecretsUnchecked, Guard: relay.Guard{Status: relay.GuardUnscanned}}
	if settings.RemoveSecrets {
		result := s.security.Clean(ctx, header.Get("Content-Type"), body)
		headers := s.security.CleanHeader(ctx, header)
		screening.Body, screening.Changed = result.Body, result.Changed
		screening.Secrets = secretStatus(worst(result.Status, headers.Status))
		for _, f := range slices.Concat(result.Findings, headers.Findings) {
			screening.Findings = append(screening.Findings, relay.Finding{
				Rule: f.Rule, Confidence: string(f.Confidence), Place: f.Place, Removed: f.Removed,
			})
		}
	}
	if !settings.WarnInjection {
		return screening
	}

	// After the secrets are gone, so that the detector doesn't get them. It does
	// when the org turned their removal off.
	verdict, err := s.security.Scan(ctx, orgID, header.Get("Content-Type"), screening.Body)
	if err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "scan a result", "org_id", orgID, "error", err)
	}
	screening.Guard = relay.Guard{Status: guardStatus(verdict.Guard), Score: verdict.Score, Whole: verdict.Whole}
	if verdict.Guard == security.GuardFlagged {
		screening.Findings = append(screening.Findings, relay.Finding{
			Rule: relay.RuleInjection, Confidence: string(security.ConfidenceMedium), Place: verdict.Place,
		})
	}

	return screening
}

func guardStatus(guard security.Guard) relay.GuardStatus {
	switch guard {
	case security.GuardClean:
		return relay.GuardClean
	case security.GuardFlagged:
		return relay.GuardFlagged
	case security.GuardUnscanned:
		return relay.GuardUnscanned
	default:
		return relay.GuardUnscanned
	}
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
