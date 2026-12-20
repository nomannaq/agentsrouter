package accounts

import "fmt"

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
