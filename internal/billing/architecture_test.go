package billing

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const moneyTables = `(budgets|budget_usage|reservations)`

// Only billing names the money tables, and no model exists for one, so nobody
// can change money without billing's guarded statements.
func TestOnlyBillingTouchesMoneyTables(t *testing.T) {
	const root = "../.."
	query := regexp.MustCompile(`(?i)\b(from|into|update|join|table|truncate|only)\s+"?` + moneyTables + `\b|\(\s*"` + moneyTables + `"`)
	model := regexp.MustCompile(`(?i)\btype\s+(budget|budgetusage|reservation)s?\s+struct|"` + moneyTables + `"`)

	for _, sample := range []string{"select id from budgets", `db.Table("reservations")`, "UPDATE budget_usage set"} {
		if !query.MatchString(sample) {
			t.Fatalf("the check misses %q", sample)
		}
	}
	scanned := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, _ := filepath.Rel(root, path)
		if entry.IsDir() {
			switch name {
			case "node_modules", ".git", "internal/billing", "database/migrations", "tests":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path) //nolint:gosec // G304: walks this repo's own source.
		if err != nil {
			return err
		}
		scanned++
		if found := query.Find(source); found != nil {
			t.Errorf("%s uses a money table: %q. Call a billing method instead.", name, found)
		}
		if found := model.Find(source); strings.HasPrefix(name, "models/") && found != nil {
			t.Errorf("%s declares a model for a money table: %q", name, found)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if scanned < 50 {
		t.Errorf("scanned %d files, so the walk is looking in the wrong place", scanned)
	}
}
