package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

// The database itself refuses to take an org below its floor, whatever the code does.
func TestAnOrgCannotGoBelowItsFloor(t *testing.T) {
	client := tests.New(t)

	_, err := db.Exec(client.Context(), "insert into orgs (name, balance_micro, reserved_micro) values ('x', 10, 11)")
	if db.FailureOf(err) != db.CheckViolation || !strings.Contains(err.Error(), "within_floor") {
		t.Fatalf("want within_floor violation, got %v", err)
	}
}
