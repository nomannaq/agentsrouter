package billing

import (
	"fmt"
	"slices"
)

// ReservationState is where a reservation is in its lifecycle.
// The reservations check allows these values.
type ReservationState string

const (
	// ReservationReserved holds the maximum price while the call runs.
	ReservationReserved ReservationState = "reserved"
	// ReservationSettled counted the call's price.
	ReservationSettled ReservationState = "settled"
	// ReservationReleased counted nothing, because the call was never sent.
	ReservationReleased ReservationState = "released"
	// ReservationExpired counted the maximum, because the call never reported
	// back. Only the sweep, expire_reservations(), sets it.
	ReservationExpired ReservationState = "expired"
)

// reservationTransitions lists the states each state may move to.
// A final state maps to an empty list.
var reservationTransitions = map[ReservationState][]ReservationState{
	ReservationReserved: {ReservationSettled, ReservationReleased, ReservationExpired},
	ReservationSettled:  {},
	ReservationReleased: {},
	ReservationExpired:  {},
}

// ParseReservationState checks a state read from outside the program.
func ParseReservationState(s string) (ReservationState, error) {
	switch state := ReservationState(s); state {
	case ReservationReserved, ReservationSettled, ReservationReleased, ReservationExpired:
		return state, nil
	default:
		return "", fmt.Errorf("billing: parse reservation state: %q", s)
	}
}

// reservationFrom lists the states that may move to to, for a state = any(?) update.
func reservationFrom(to ReservationState) []string {
	var from []string
	for state, next := range reservationTransitions {
		if slices.Contains(next, to) {
			from = append(from, string(state))
		}
	}

	return from
}
