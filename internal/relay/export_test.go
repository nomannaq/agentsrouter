package relay

var Trust = trust

func SetResponseCap(s *Service, cap int64) {
	s.responseCap = cap
}

func CallEnumValues() map[string][]string {
	return map[string][]string{
		"calls_outcome_check":           {string(outcomeCompleted), string(outcomeTimeout), string(outcomeCanceled), string(outcomeUnreachable), string(outcomeTooLarge), string(outcomeUndecodable)},
		"calls_credential_source_check": {string(credentialOwn), string(credentialOurs)},
		"calls_guard_action_check":      {string(guardPass), string(guardAnnotate), string(guardRedact), string(guardBlock)},
	}
}
