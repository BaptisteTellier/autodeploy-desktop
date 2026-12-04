package server

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestViewKeysTranslated: every literal key a view passes to t, tjs or
// helpTip exists in both languages (a removed key shows up raw on the page).
func TestViewKeysTranslated(t *testing.T) {
	re := regexp.MustCompile(`\{\{-?\s*(?:t|tjs|helpTip) "([a-z0-9_.]+)"`)
	entries, err := fs.Glob(viewsFS, "views/*.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		b, err := viewsFS.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			for _, lang := range []string{"en", "fr"} {
				if translate(lang, m[1]) == m[1] {
					t.Errorf("%s: key %s missing in %s", name, m[1], lang)
				}
			}
		}
	}
}

// TestListsColumns: built media list the hostname and appliance type; the
// build list hides the Exit column when no build has a non-zero exit code.
func TestListsColumns(t *testing.T) {
	s, h := newSeedServer(t)
	seedOutput(t, s, "out9", nil)
	p := getPage(t, s, h, "/media/output", "en")
	if !strings.Contains(p, "vsa-out9") || !strings.Contains(p, `<span class="ad-tag">VSA</span>`) {
		t.Error("hostname or appliance column missing on built media")
	}
	if b := getPage(t, s, h, "/builds", "en"); strings.Contains(b, translate("en", "th.exit")+"<") {
		t.Error("Exit column shown with no non-zero exit code")
	}
}

// seedOutput writes a seed output folder; tweak edits the config JSON.
func seedOutput(t *testing.T, s *Server, id string, tweak map[string]any) {
	t.Helper()
	dir := filepath.Join(s.deps.DataDir, "output", id)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{
		"LegacyISOPatch": false, "ApplianceType": "VSA", "Hostname": "vsa-" + id, "UseDHCP": true,
		"InstallMode": "install", "SeedISO": id + "_seed.iso", "VeeamAdminPassword": "Adm1n!Passw0rd#xyz",
	}
	for k, v := range tweak {
		cfg[k] = v
	}
	raw, _ := json.Marshal(cfg)
	for name, body := range map[string][]byte{jobConfigName: raw, id + "_seed.iso": []byte("iso")} {
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
}
