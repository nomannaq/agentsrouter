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
	settings := s.settings(ctx, orgID)
	screening := relay.Screening{Body: body, Secrets: relay.SecretsUnchecked, Guard: relay.Guard{Status: relay.GuardUnscanned}}
	if settings.RemoveSecrets {
		result := s.security.Clean(ctx, header.Get("Content-Type"), body)
		headers := s.security.CleanHeader(ctx, header)
		screening.Body, screening.Changed = result.Body, result.Changed
		screening.Secrets = secretStatus(worst(result.Status, headers.Status))
		screening.Findings = relayFindings(slices.Concat(result.Findings, headers.Findings))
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

func (s relayScreener) ScreenInput(ctx context.Context, orgID int64, args []byte) relay.InputScreening {
	input := s.security.CheckInput(ctx, args)
	// Most calls end here, without a query for the settings.
	if input.Finished && len(input.Findings) == 0 || !s.settings(ctx, orgID).RefuseSecrets {
		return relay.InputScreening{Finished: true}
	}

	return relay.InputScreening{Refuse: input.Secret, Finished: input.Finished, Findings: relayFindings(input.Findings)}
}

// settings has everything on when the org's settings can't be read.
func (s relayScreener) settings(ctx context.Context, orgID int64) security.Settings {
	settingsCtx, cancel := context.WithTimeout(ctx, settingsTimeout)
	defer cancel()
	settings, err := s.security.Settings(settingsCtx, orgID)
	if err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "read guard settings, so everything is on", "org_id", orgID, "error", err)
	}

	return settings
}

func relayFindings(findings []security.Finding) []relay.Finding {
	var converted []relay.Finding
	for _, f := range findings {
		converted = append(converted, relay.Finding{
			Rule: f.Rule, Confidence: string(f.Confidence), Place: f.Place, Removed: f.Removed,
		})
	}

	return converted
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
