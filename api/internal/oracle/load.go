package oracle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// fixtureDir is relative to this package (api/internal/oracle).
const fixtureDir = "../../test/fixtures/oracle"

// LoadFixtures reads and parses every committed oracle fixture.
func LoadFixtures(t *testing.T) []Fixture {
	t.Helper()
	entries, err := os.ReadDir(fixtureDir)
	if err != nil {
		t.Fatalf("read fixture dir: %v", err)
	}
	var out []Fixture
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(fixtureDir, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		var f Fixture
		if err := json.Unmarshal(b, &f); err != nil {
			t.Fatalf("parse %s: %v", e.Name(), err)
		}
		f.Name = e.Name()
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
