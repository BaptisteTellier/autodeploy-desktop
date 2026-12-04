package server

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// TestWizardBuildPost: the wizard posts its JSON config to /jobs. Public
// example values answer 422 JSON; with confirm_public=1 the build starts (303).
func TestWizardBuildPost(t *testing.T) {
	s, h := newSeedServer(t)
	cfg := map[string]any{
		"LegacyISOPatch":     false,
		"ApplianceType":      "VSA",
		"InstallMode":        "reinstall",
		"Hostname":           "vsa-wiz01",
		"UseDHCP":            true,
		"VeeamAdminPassword": "Aa1!Bb2!Cc3!Dd4!", // a known public value
	}
	raw, _ := json.Marshal(cfg)
	post := func(extra url.Values) *http.Response {
		v := url.Values{"from": {"wizard"}, "config_json": {string(raw)}}
		for k, vs := range extra {
			v[k] = vs
		}
		return postJob(h, s, v).Result()
	}

	res := post(nil)
	if res.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", res.StatusCode)
	}
	var out struct {
		PublicValues []string `json:"public_values"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || len(out.PublicValues) == 0 {
		t.Fatalf("public values not reported as JSON: %v %+v", err, out)
	}

	res = post(url.Values{"confirm_public": {"1"}})
	if res.StatusCode != http.StatusSeeOther || !strings.HasPrefix(res.Header.Get("Location"), "/jobs/") {
		t.Fatalf("status %d location %q, want 303 to /jobs/<id>", res.StatusCode, res.Header.Get("Location"))
	}
	id := strings.TrimPrefix(res.Header.Get("Location"), "/jobs/")
	if j, ok := s.deps.JobManager.Get(id); ok {
		<-j.Done()
	}

	// Validation errors come back as JSON too.
	bad, _ := json.Marshal(map[string]any{"LegacyISOPatch": false, "ApplianceType": "VSA", "Hostname": ""})
	rec := postJob(h, s, url.Values{"from": {"wizard"}, "config_json": {string(bad)}})
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), `"errors"`) {
		t.Errorf("validation errors: status %d body %s", rec.Code, rec.Body.String())
	}
}

// TestJourneyStripRendered: the strip appears on the wizard and the expert
// form with the current step marked.
func TestJourneyStripRendered(t *testing.T) {
	s, h := newSeedServer(t)
	for path, cur := range map[string]string{"/wizard": "Configure", "/new": "Configure"} {
		body := getPage(t, s, h, path, "")
		i := strings.Index(body, `aria-current="step"`)
		if i < 0 || !strings.Contains(body[i:i+200], cur) {
			t.Errorf("%s: journey strip missing or wrong current step", path)
		}
	}
}
