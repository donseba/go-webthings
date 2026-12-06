package testsuite

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSchemaEveryDatabase checks that every schema file of core and the
// bundled modules exists for SQLite, PostgreSQL and MySQL. A site's own
// module may have files for its own database only (see db.ApplySchema), but
// go-webthings runs on all three.
func TestSchemaEveryDatabase(t *testing.T) {
	flavours := []string{"sqlite", "postgres", "mysql"}
	scanner := bufio.NewScanner(bytes.NewReader(goList(t, "-f", "{{.Dir}}", "./...")))
	checked := 0

	for scanner.Scan() {
		folder := filepath.Join(scanner.Text(), "schema")

		entries, err := os.ReadDir(folder)
		if os.IsNotExist(err) {
			continue
		}

		if err != nil {
			t.Fatal(err)
		}

		names := map[string]bool{}
		for _, entry := range entries {
			names[entry.Name()] = true
		}

		for name := range names {
			base, flavour, ok := splitFlavour(name)
			if !ok {
				continue
			}

			checked++

			for _, other := range flavours {
				if other != flavour && !names[base+"."+other+".sql"] {
					t.Errorf("%s: %s has no %s.%s.sql", folder, name, base, other)
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	if checked == 0 {
		t.Fatal("found no schema files")
	}
}

// splitFlavour splits "20261004000000_init.postgres.sql" into its version
// with description and its flavour.
func splitFlavour(name string) (string, string, bool) {
	trimmed, ok := strings.CutSuffix(name, ".sql")
	if !ok {
		return "", "", false
	}

	dot := strings.LastIndex(trimmed, ".")
	if dot < 0 {
		return "", "", false
	}

	return trimmed[:dot], trimmed[dot+1:], true
}
