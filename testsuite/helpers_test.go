package testsuite

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	webthings "github.com/donseba/go-webthings"
	"github.com/donseba/go-webthings/content"
	"github.com/donseba/go-webthings/frontend"
)

// Helpers shared by the tests of this package.

// writeFiles writes files below dir, creating folders.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()

	for name, source := range files {
		path := filepath.Join(dir, name)

		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// screens is a module with a screen, a broken screen and an action, mounted on
// a page, to look at what module screens get.
func screens(asset *string) webthings.Module {
	return webthings.Module{
		Type:  "probe",
		Key:   "probe",
		Title: "Probe",
		Templates: []frontend.Template{
			{Name: "screen", Data: ""},
			{Name: "broken", Data: ""},
		},
		Setup: func(env webthings.Env) (webthings.Parts, error) {
			routes := env.Frontend.Router()

			routes.Get("/{$}", func(w http.ResponseWriter, r *http.Request) {
				env.Frontend.Render(w, r, frontend.Content{Template: "screen", Title: "Screen", Data: *asset})
			})

			routes.Get("/broken", func(w http.ResponseWriter, r *http.Request) {
				env.Frontend.Render(w, r, frontend.Content{Template: "broken", Title: "Broken"})
			})

			routes.Get("/gone", func(w http.ResponseWriter, r *http.Request) {
				env.Frontend.Fail(w, r, content.ErrNotFound)
			})

			routes.Get("/failing", func(w http.ResponseWriter, r *http.Request) {
				env.Frontend.Fail(w, r, errors.New("probe storage is down"))
			})

			env.Actions().HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				if _, err := io.ReadAll(r.Body); err != nil {
					http.Error(w, "too_large", http.StatusRequestEntityTooLarge)

					return
				}

				w.WriteHeader(http.StatusNoContent)
			})

			return webthings.Parts{Public: routes}, nil
		},
	}
}

// idAttribute finds the id attributes of a page.
var idAttribute = regexp.MustCompile(`\sid="([^"]+)"`)

// expectUniqueIDs fails for every id that occurs more than once on page: a
// label, an aria reference or a link to it finds only the first.
func expectUniqueIDs(t *testing.T, page string) {
	t.Helper()

	count := map[string]int{}

	for _, m := range idAttribute.FindAllStringSubmatch(page, -1) {
		count[m[1]]++
	}

	var doubled []string

	for id, n := range count {
		if n > 1 {
			doubled = append(doubled, id)
		}
	}

	slices.Sort(doubled)

	for _, id := range doubled {
		t.Errorf("the id %q occurs %d times", id, count[id])
	}
}

// expectLabel checks that the field with id on page has a label of its own
// that starts with text, as go-form renders it: the label's for and the
// field's aria-labelledby.
func expectLabel(t *testing.T, page, id, text string) {
	t.Helper()

	label := regexp.MustCompile(`<label[^>]*\sfor="` + regexp.QuoteMeta(id) + `"[^>]*>\s*` + regexp.QuoteMeta(text))
	if !label.MatchString(page) {
		t.Errorf("no label %q for the field %q", text, id)
	}

	if !strings.Contains(page, `aria-labelledby="`+id+`_label"`) {
		t.Errorf("the field %q is not labelled by %q", id, id+"_label")
	}
}
