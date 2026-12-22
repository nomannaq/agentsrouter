package relay_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrustRootsIsOnlyCalledFromTests(t *testing.T) {
	err := filepath.WalkDir("../..", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if name == "node_modules" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path) //nolint:gosec // The path comes from walking the local module.
		if err != nil {
			return err
		}
		for line := range bytes.SplitSeq(source, []byte("\n")) {
			if bytes.Contains(line, []byte("TrustRoots(")) && !bytes.HasPrefix(line, []byte("func (s *Service) TrustRoots(")) {
				t.Errorf("%s calls TrustRoots outside a test", path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
