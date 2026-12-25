package accounts

import (
	"fmt"
	"slices"
)

// InvitationState is where an invitation is in its lifecycle.
// The invitations check allows these values.
type InvitationState string

const (
	InvitationPending  InvitationState = "pending"
	InvitationAccepted InvitationState = "accepted"
	InvitationDeclined InvitationState = "declined"
	InvitationRevoked  InvitationState = "revoked"
	InvitationExpired  InvitationState = "expired"
)

// invitationTransitions lists the states each state may move to.
// A final state maps to an empty list.
var invitationTransitions = map[InvitationState][]InvitationState{
	InvitationPending:  {InvitationAccepted, InvitationDeclined, InvitationRevoked, InvitationExpired},
	InvitationAccepted: {},
	InvitationDeclined: {},
	InvitationRevoked:  {},
	InvitationExpired:  {},
}

// ParseInvitationState checks a state read from outside the program.
func ParseInvitationState(s string) (InvitationState, error) {
	switch InvitationState(s) {
	case InvitationPending:
		return InvitationPending, nil
	case InvitationAccepted:
		return InvitationAccepted, nil
	case InvitationDeclined:
		return InvitationDeclined, nil
	case InvitationRevoked:
		return InvitationRevoked, nil
	case InvitationExpired:
		return InvitationExpired, nil
	default:
		return "", fmt.Errorf("accounts: parse invitation state: %q", s)
	}
}

// invitationFrom lists the states that may move to to, for a state = any(?) update.
func invitationFrom(to InvitationState) []string {
	var from []string
	for state, next := range invitationTransitions {
		for _, candidate := range next {
			if candidate == to {
				from = append(from, string(state))
			}
		}
	}

	return from
}

// KeyState is where an API key or connected app is in its lifecycle. The
// api_keys check allows these values. Expiring isn't a state: nothing happens
// at that moment, so expires_at alone decides it (see Key.Status).
type KeyState string

const (
	KeyActive KeyState = "active"
	// KeyDisabled means someone turned the key off, and can turn it on again. An app can't be.
	KeyDisabled KeyState = "disabled"
	// KeyRevoked is what people see as a deleted key or a disconnected app. The
	// row stays, because calls and the audit log refer to it.
	KeyRevoked KeyState = "revoked"
)

var keyTransitions = map[KeyState][]KeyState{
	KeyActive:   {KeyDisabled, KeyRevoked},
	KeyDisabled: {KeyActive, KeyRevoked},
	KeyRevoked:  {},
}

// ParseKeyState checks a state read from outside the program.
func ParseKeyState(s string) (KeyState, error) {
	switch state := KeyState(s); state {
	case KeyActive, KeyDisabled, KeyRevoked:
		return state, nil
	default:
		return "", fmt.Errorf("accounts: parse key state: %q", s)
	}
}

// keyFrom lists the states that may move to the target state.
func keyFrom(to KeyState) []string {
	var from []string
	for state, next := range keyTransitions {
		if slices.Contains(next, to) {
			from = append(from, string(state))
		}
	}
	return from
}

// ProviderKeyState is where a stored provider key is in its lifecycle.
// The provider_keys check allows these values.
type ProviderKeyState string

const (
	ProviderKeyUnverified ProviderKeyState = "unverified"
	ProviderKeyActive     ProviderKeyState = "active"
	ProviderKeyInvalid    ProviderKeyState = "invalid"
	ProviderKeyDisabled   ProviderKeyState = "disabled"
)

var providerKeyTransitions = map[ProviderKeyState][]ProviderKeyState{
	ProviderKeyUnverified: {ProviderKeyActive, ProviderKeyInvalid, ProviderKeyDisabled},
	ProviderKeyActive:     {ProviderKeyInvalid, ProviderKeyDisabled, ProviderKeyUnverified},
	ProviderKeyInvalid:    {ProviderKeyUnverified},
	ProviderKeyDisabled:   {ProviderKeyUnverified},
}

// ParseProviderKeyState checks a state read from outside the program.
func ParseProviderKeyState(s string) (ProviderKeyState, error) {
	switch state := ProviderKeyState(s); state {
	case ProviderKeyUnverified, ProviderKeyActive, ProviderKeyInvalid, ProviderKeyDisabled:
		return state, nil
	default:
		return "", fmt.Errorf("accounts: parse provider key state: %q", s)
	}
}

// Usable reports whether calls may use a key in this state.
func (s ProviderKeyState) Usable() bool {
	switch s {
	case ProviderKeyUnverified, ProviderKeyActive:
		return true
	case ProviderKeyInvalid, ProviderKeyDisabled:
		return false
	default:
		return false
	}
}

// providerKeyFrom lists the states that may move to the target state.
func providerKeyFrom(to ProviderKeyState) []string {
	var from []string
	for state, next := range providerKeyTransitions {
		for _, candidate := range next {
			if candidate == to {
				from = append(from, string(state))
			}
		}
	}
	return from
}

// LinkedAccountState is where a linked account is in its lifecycle.
// The linked_accounts check allows these values.
type LinkedAccountState string

const (
	LinkedAccountActive LinkedAccountState = "active"
	// LinkedAccountExpired means the app refused our access. Signing in again makes it active.
	LinkedAccountExpired LinkedAccountState = "expired"
)

var linkedAccountTransitions = map[LinkedAccountState][]LinkedAccountState{
	LinkedAccountActive:  {LinkedAccountExpired},
	LinkedAccountExpired: {LinkedAccountActive},
}

// ParseLinkedAccountState checks a state read from outside the program.
func ParseLinkedAccountState(s string) (LinkedAccountState, error) {
	switch state := LinkedAccountState(s); state {
	case LinkedAccountActive, LinkedAccountExpired:
		return state, nil
	default:
		return "", fmt.Errorf("accounts: parse linked account state: %q", s)
	}
}

// linkedAccountFrom lists the states that may move to the target state.
func linkedAccountFrom(to LinkedAccountState) []string {
	var from []string
	for state, next := range linkedAccountTransitions {
		if slices.Contains(next, to) {
			from = append(from, string(state))
		}
	}
	return from
}
