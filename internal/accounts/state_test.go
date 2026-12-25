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

func TestKeyTransitions(t *testing.T) {
	states := []KeyState{KeyActive, KeyDisabled, KeyRevoked}
	// Rows and columns follow the order in states.
	allowed := [3][3]bool{
		{false, true, true},
		{true, false, true},
		{false, false, false},
	}
	if len(keyTransitions) != len(states) {
		t.Fatalf("transition table has %d states, want %d", len(keyTransitions), len(states))
	}
	for i, from := range states {
		if parsed, err := ParseKeyState(string(from)); err != nil || parsed != from {
			t.Errorf("parse %q = %q, %v", from, parsed, err)
		}
		for j, to := range states {
			if got := slices.Contains(keyFrom(to), string(from)); got != allowed[i][j] {
				t.Errorf("%s to %s = %t, want %t", from, to, got, allowed[i][j])
			}
		}
	}
	if _, err := ParseKeyState("expired"); err == nil {
		t.Error("expected an unknown state to fail")
	}
}

func TestProviderKeyTransitions(t *testing.T) {
	states := []ProviderKeyState{
		ProviderKeyUnverified, ProviderKeyActive, ProviderKeyInvalid, ProviderKeyDisabled,
	}
	// Rows and columns follow the order in states.
	allowed := [4][4]bool{
		{false, true, true, true},
		{true, false, true, true},
		{true, false, false, false},
		{true, false, false, false},
	}
	for i, from := range states {
		parsed, err := ParseProviderKeyState(string(from))
		if err != nil || parsed != from {
			t.Fatalf("parse %q = %q, %v", from, parsed, err)
		}
		next, ok := providerKeyTransitions[from]
		if !ok {
			t.Fatalf("missing transition entry for %q", from)
		}
		for j, to := range states {
			if got := slices.Contains(next, to); got != allowed[i][j] {
				t.Errorf("transition %s to %s = %t, want %t", from, to, got, allowed[i][j])
			}
			if got := slices.Contains(providerKeyFrom(to), string(from)); got != allowed[i][j] {
				t.Errorf("providerKeyFrom(%s) contains %s = %t, want %t", to, from, got, allowed[i][j])
			}
		}
	}
	if _, err := ParseProviderKeyState("pending"); err == nil {
		t.Fatal("expected unknown provider key state to fail")
	}
}

func TestProviderKeyUsable(t *testing.T) {
	for state, want := range map[ProviderKeyState]bool{
		ProviderKeyUnverified: true, ProviderKeyActive: true, ProviderKeyInvalid: false, ProviderKeyDisabled: false, "": false,
	} {
		if got := state.Usable(); got != want {
			t.Errorf("%q usable = %v, want %v", state, got, want)
		}
	}
}

func TestLinkedAccountTransitions(t *testing.T) {
	allowed := map[LinkedAccountState]LinkedAccountState{
		LinkedAccountActive: LinkedAccountExpired, LinkedAccountExpired: LinkedAccountActive,
	}
	if len(linkedAccountTransitions) != len(allowed) {
		t.Fatalf("transition table has %d states, want %d", len(linkedAccountTransitions), len(allowed))
	}
	for from, only := range allowed {
		if parsed, err := ParseLinkedAccountState(string(from)); err != nil || parsed != from {
			t.Errorf("parse %q = %q, %v", from, parsed, err)
		}
		for to := range allowed {
			if got := slices.Contains(linkedAccountFrom(to), string(from)); got != (to == only) {
				t.Errorf("%s to %s = %t", from, to, got)
			}
		}
	}
	if _, err := ParseLinkedAccountState("pending"); err == nil {
		t.Error("expected an unknown state to fail")
	}
}
