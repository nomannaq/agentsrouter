package services

import (
	"testing"

	"go.laravel.com/config"
)

func TestRelayMaxCalls(t *testing.T) {
	for _, tc := range []struct {
		name string
		vars map[string]string
		want int
	}{
		{name: "unset", want: 32},
		{name: "empty", vars: map[string]string{"RELAY_MAX_CALLS": ""}, want: 32},
		{name: "explicit", vars: map[string]string{"RELAY_MAX_CALLS": "5"}, want: 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := relayMaxCalls(config.NewEnv(tc.vars)); got != tc.want {
				t.Errorf("RELAY_MAX_CALLS = %d, want %d", got, tc.want)
			}
		})
	}
	for _, value := range []string{"0", "-1", "x"} {
		t.Run(value, func(t *testing.T) {
			defer func() {
				if got := recover(); got != "RELAY_MAX_CALLS must be a positive integer" {
					t.Errorf("RELAY_MAX_CALLS %q panic = %v", value, got)
				}
			}()
			relayMaxCalls(config.NewEnv(map[string]string{"RELAY_MAX_CALLS": value}))
		})
	}
}
