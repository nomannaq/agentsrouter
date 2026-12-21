package relay

import "testing"

func TestCallEnumParsers(t *testing.T) {
	checkParser(t, parseOutcome, CallEnumValues()["calls_outcome_check"])
	checkParser(t, parseCredentialSource, CallEnumValues()["calls_credential_source_check"])
	checkParser(t, parseGuardAction, CallEnumValues()["calls_guard_action_check"])
}

func checkParser[T ~string](t *testing.T, parse func(string) (T, error), values []string) {
	t.Helper()
	for _, value := range values {
		if got, err := parse(value); err != nil || string(got) != value {
			t.Errorf("parse %q = %q, %v", value, got, err)
		}
	}
	if _, err := parse("unknown"); err == nil {
		t.Error("accepted invalid enum value")
	}
}
