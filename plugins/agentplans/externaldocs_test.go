package agentplans

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ghmeier/operator/internal/config/configtest"
	"github.com/ghmeier/operator/internal/plugin"
	"github.com/ghmeier/operator/internal/plugin/plugintest"
)

func externalListing(t *testing.T, apl *fakeApl) (checkoutPath, documentPath string) {
	t.Helper()
	checkoutPath = filepath.Join(t.TempDir(), "storefront")
	documentPath = filepath.Join(t.TempDir(), "sign-in.md")
	if err := os.MkdirAll(checkoutPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(documentPath, []byte("The form has two fields.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	listing, err := json.Marshal(map[string]any{"files": []map[string]any{{
		"file": "plan/sign-in.md", "path": documentPath, "type": "plan",
		"meta": map[string]any{"title": "Plan the sign-in form", "status": "active", "author": "Sign-in agent", "updated": "2026-12-11"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	apl.listings[checkoutPath] = listing
	return checkoutPath, documentPath
}

func externalSettings(checkoutPath string) string {
	return "[agent_plans]\nrepositories = [\"" + checkoutPath + "\"]\ncommand = [\"agents\", \"docs\"]\n"
}

func TestAConfiguredCommandListsTheDocumentsInPlaceOfApl(t *testing.T) {
	apl := installFakeApl(t, false)
	checkoutPath, documentPath := externalListing(t, apl)
	loaded, err := loadSettings(configtest.Load(t, externalSettings(checkoutPath)).Section, configtest.ResolveIn(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}

	rows, err := loaded.load()

	if err != nil || len(rows) != 1 {
		t.Fatalf("rows = %+v, err = %v", rows, err)
	}
	row := rows[0].(Row)
	if row.Path != documentPath || row.Doc.Author != "Sign-in agent" || !slices.Contains(row.Statuses, "completed") {
		t.Fatalf("row = %+v", row)
	}
	if !strings.Contains(row.MessagePrefill(), "File: plan/sign-in.md\n") {
		t.Fatalf("prefill = %q", row.MessagePrefill())
	}
	for _, made := range apl.calls {
		if !slices.Equal(made.arguments[:2], []string{"agents", "docs"}) || made.directory != checkoutPath {
			t.Fatalf("call = %+v, expected only the configured command", made)
		}
	}
}

func TestADocumentFromAConfiguredCommandOpensFromItsPathWithItsNotes(t *testing.T) {
	apl := installFakeApl(t, false)
	apl.notes = cannedNotes
	checkoutPath, _ := externalListing(t, apl)
	host, err := plugin.NewHost("config.toml", configtest.Load(t, "plugins = [\"agent_plans\"]\n"+externalSettings(checkoutPath)), []plugin.Plugin{&agentPlansPlugin{}})
	if err != nil {
		t.Fatal(err)
	}
	model := host.Model()
	plugintest.Resize(t, model, 160, 40)
	plugintest.Start(t, model)

	plugintest.Press(t, model, "enter")

	if lineWith(model, "The form has two fields.") == "" || lineWith(model, "Step one landed in #12") == "" {
		t.Fatalf("screen = %q", screenLines(model))
	}
}

func TestSavedRowsFromAConfiguredCommandKeepTheirPath(t *testing.T) {
	apl := installFakeApl(t, false)
	checkoutPath, _ := externalListing(t, apl)
	loaded, err := loadSettings(configtest.Load(t, externalSettings(checkoutPath)).Section, configtest.ResolveIn(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := loaded.load()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := board(loaded).Restore(saved)

	if err != nil || len(restored) != 1 || restored[0].(Row).Path != rows[0].(Row).Path {
		t.Fatalf("restored = %+v, err = %v", restored, err)
	}
}

func TestSettingsRejectAnEmptyCommand(t *testing.T) {
	checkoutPath := t.TempDir()
	text := strings.Replace(externalSettings(checkoutPath), `["agents", "docs"]`, "[]", 1)

	_, err := loadSettings(configtest.Load(t, text).Section, configtest.ResolveIn(t.TempDir()))

	if err == nil || !strings.Contains(err.Error(), "[agent_plans] command") {
		t.Fatalf("err = %v", err)
	}
}

func TestAPinnedDocumentIsListedBeforeNewerOnes(t *testing.T) {
	apl := installFakeApl(t, false)
	checkoutPath, _ := externalListing(t, apl)
	apl.listings[checkoutPath] = []byte(`{"files": [
		{"file": "plan/new.md", "type": "plan", "meta": {"updated": "2026-12-12"}},
		{"file": "plan/pinned.md", "type": "plan", "meta": {"updated": "2026-12-01", "pinned": true}},
		{"file": "plan/newest.md", "type": "plan", "meta": {"updated": "2026-12-13"}}
	]}`)
	loaded, err := loadSettings(configtest.Load(t, externalSettings(checkoutPath)).Section, configtest.ResolveIn(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}

	rows, err := loaded.load()

	var files []string
	for _, row := range rows {
		files = append(files, row.(Row).Doc.File)
	}
	if expected := []string{"plan/pinned.md", "plan/newest.md", "plan/new.md"}; err != nil || !slices.Equal(files, expected) {
		t.Fatalf("files = %q, err = %v", files, err)
	}
}
