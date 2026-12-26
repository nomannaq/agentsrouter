package relay

import "time"

func SetResponseCap(s *Service, cap int64) {
	s.responseCap = cap
}

func CallEnumValues() map[string][]string {
	return map[string][]string{
		"calls_outcome_check":           {string(outcomeCompleted), string(outcomeTimeout), string(outcomeCanceled), string(outcomeUnreachable), string(outcomeTooLarge), string(outcomeUndecodable), string(outcomeNoProviderKey), string(outcomeOverBudget), string(outcomeNotAllowed), string(outcomeSite), string(outcomeSecretInInput)},
		"calls_credential_source_check": {string(credentialOwn), string(credentialOurs)},
		"calls_guard_action_check":      {string(guardPass), string(guardAnnotate), string(guardRedact), string(guardBlock)},
		"calls_secrets_status_check":    {string(SecretsClean), string(SecretsRedacted), string(SecretsUnchecked)},
	}
}

// SetTestTimeouts lets external integration tests use shorter deadlines.
func (s *Service) SetTestTimeouts(slotWait, queryTimeout time.Duration) {
	s.slotWait = slotWait
	s.queryTimeout = queryTimeout
}

// SetOrgCalls lets tests fill the process's slots from one org.
func (s *Service) SetOrgCalls(limit int) { s.orgCalls = limit }

// Wait drains background key-use reports in tests.
func (s *Service) Wait() { s.wait() }

// SetScreener lets tests choose what screening answers.
func SetScreener(s *Service, screener Screener) { s.screener = screener }
