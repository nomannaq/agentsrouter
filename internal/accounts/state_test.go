package accounts

import (
	"slices"
	"testing"
)

func TestInvitationTransitions(t *testing.T) {
	states := []InvitationState{InvitationPending, InvitationAccepted, InvitationDeclined, InvitationRevoked, InvitationExpired}
	if len(invitationTransitions) != len(states) {
		t.Fatalf("transition table has %d states, want %d", len(invitationTransitions), len(states))
	}

	allowed := []struct{ from, to InvitationState }{
		{InvitationPending, InvitationAccepted},
		{InvitationPending, InvitationDeclined},
		{InvitationPending, InvitationRevoked},
		{InvitationPending, InvitationExpired},
	}
	for _, from := range states {
		next, ok := invitationTransitions[from]
		if !ok {
			t.Errorf("%s is missing from the transition table", from)
			continue
		}
		if from != InvitationPending && len(next) != 0 {
			t.Errorf("%s is final but allows %v", from, next)
		}
		for i, to := range next {
			if slices.Contains(next[:i], to) {
				t.Errorf("%s lists %s twice", from, to)
			}
		}
		for _, to := range states {
			want := slices.Contains(allowed, struct{ from, to InvitationState }{from, to})
			got := slices.Contains(invitationTransitions[from], to)
			if got != want {
				t.Errorf("%s -> %s allowed = %v, want %v", from, to, got, want)
			}
		}
	}
}

func TestInvitationFrom(t *testing.T) {
	for _, to := range []InvitationState{InvitationAccepted, InvitationDeclined, InvitationRevoked, InvitationExpired} {
		got := invitationFrom(to)
		if len(got) != 1 || got[0] != string(InvitationPending) {
			t.Errorf("from %s = %v, want pending", to, got)
		}
	}
	if got := invitationFrom(InvitationPending); len(got) != 0 {
		t.Errorf("from pending = %v, want none", got)
	}
}

func TestParseInvitationState(t *testing.T) {
	for _, state := range []InvitationState{InvitationPending, InvitationAccepted, InvitationDeclined, InvitationRevoked, InvitationExpired} {
		got, err := ParseInvitationState(string(state))
		if err != nil || got != state {
			t.Fatalf("Parse(%q) = %q, %v", state, got, err)
		}
	}
	if _, err := ParseInvitationState("nope"); err == nil {
		t.Fatal("Parse(nope) succeeded")
	}
}
