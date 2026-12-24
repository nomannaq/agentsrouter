package billing

import (
	"slices"
	"testing"
	"time"

	"app/internal/money"
)

func TestReservationTransitions(t *testing.T) {
	states := []ReservationState{ReservationReserved, ReservationSettled, ReservationReleased, ReservationExpired}
	if len(reservationTransitions) != len(states) {
		t.Fatalf("transition table has %d states, want %d", len(reservationTransitions), len(states))
	}
	for _, from := range states {
		if _, ok := reservationTransitions[from]; !ok {
			t.Errorf("%s is missing from the transition table", from)
		}
		for _, to := range states {
			// Only an open reservation moves, and it can end in any other state.
			want := from == ReservationReserved && to != ReservationReserved
			if got := slices.Contains(reservationTransitions[from], to); got != want {
				t.Errorf("%s -> %s allowed = %v, want %v", from, to, got, want)
			}
			if got := slices.Contains(reservationFrom(to), string(from)); got != want {
				t.Errorf("reservationFrom(%s) has %s = %v, want %v", to, from, got, want)
			}
		}
		if got, err := ParseReservationState(string(from)); err != nil || got != from {
			t.Errorf("ParseReservationState(%q) = %q, %v", from, got, err)
		}
	}
	for _, in := range []string{"", "Reserved", "pending"} {
		if got, err := ParseReservationState(in); err == nil || got != "" {
			t.Errorf("ParseReservationState(%q) = %q, %v, want an error", in, got, err)
		}
	}
}

// The month is UTC's, wherever the server is.
func TestPeriodIgnoresTheServersTimeZone(t *testing.T) {
	east := time.FixedZone("UTC+14", 14*60*60)
	west := time.FixedZone("UTC-11", -11*60*60)
	for _, tc := range []struct {
		now          time.Time
		start, reset string
	}{
		{time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), "2027-01-01", "2027-02-01T00:00:00Z"},
		{time.Date(2026, 12, 31, 23, 59, 59, 999, time.UTC), "2026-12-01", "2027-01-01T00:00:00Z"},
		// Already January there, still December in UTC.
		{time.Date(2027, 1, 1, 13, 59, 0, 0, east), "2026-12-01", "2027-01-01T00:00:00Z"},
		// Still December there, already January in UTC.
		{time.Date(2026, 12, 31, 13, 0, 0, 0, west), "2027-01-01", "2027-02-01T00:00:00Z"},
		{time.Date(2028, 2, 29, 12, 0, 0, 0, time.UTC), "2028-02-01", "2028-03-01T00:00:00Z"},
	} {
		period := periodStart(tc.now)
		if got := period.String(); got != tc.start {
			t.Errorf("periodStart(%s) = %s, want %s", tc.now, got, tc.start)
		}
		if got := resetsAt(period).Format(time.RFC3339); got != tc.reset {
			t.Errorf("resetsAt(%s) = %s, want %s", tc.now, got, tc.reset)
		}
	}
}

func TestUsedPercent(t *testing.T) {
	for _, tc := range []struct {
		limit           *money.Micro
		spent, reserved money.Micro
		want            int64
	}{
		{nil, 500, 0, 0},
		{new(money.Micro(0)), 0, 0, 0},
		{new(money.Micro(1000)), 799, 0, 79},
		{new(money.Micro(1000)), 700, 100, 80},
		{new(money.Micro(1000)), 1500, 0, 100}, // lowered under what is spent
		{new(money.Micro(1_000_000_000_000)), 1_000_000_000_000, 0, 100},
	} {
		if got := (Budget{Limit: tc.limit, Spent: tc.spent, Reserved: tc.reserved}).UsedPercent(); got != tc.want {
			t.Errorf("%+v: %d%%", tc, got)
		}
	}
}
