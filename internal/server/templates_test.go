package server

import (
	"io"
	"testing"
	"time"

	"github.com/BaptisteTellier/autodeploy-desktop/internal/job"
)

// TestParseTemplates ensures every embedded view parses for every supported
// language. parseTemplates panics on a malformed template, so a successful
// call is the assertion.
func TestParseTemplates(t *testing.T) {
	sets := parseTemplates()
	for _, lang := range supportedLangs {
		if sets[lang] == nil {
			t.Fatalf("no templates parsed for lang %q", lang)
		}
		for _, page := range []string{"views/form.html", "views/wizard.html"} {
			if sets[lang][page] == nil {
				t.Errorf("lang %q: template %q not parsed", lang, page)
			}
		}
	}
}

// TestExecuteDashboard executes dashboard.html (Launchpad + Console) to catch
// autoescaping errors and exercise the chipClass/short8/shortTime helpers.
func TestExecuteDashboard(t *testing.T) {
	sets := parseTemplates()
	data := map[string]any{
		"RecentJobs":  []job.JobView{{ID: "job00001abc", State: job.StateDone, Hostname: "VSADEMO", Appliance: "VSA", FinishedAt: time.Now()}},
		"SourceISOs":  []isoFile{{Name: "VeeamSoftwareAppliance.iso", Size: 16500000000}},
		"KPIIsos":     3,
		"KPIIsosMeta": "2 succeeded",
		"KPISources":  1,
		"KPISourceSz": int64(16500000000),
		"Desktop":     true,
	}
	for _, lang := range supportedLangs {
		tmpl := sets[lang]["views/dashboard.html"]
		if tmpl == nil {
			t.Fatalf("lang %q: views/dashboard.html not parsed", lang)
		}
		if err := tmpl.ExecuteTemplate(io.Discard, "layout.html", data); err != nil {
			t.Errorf("lang %q: dashboard execute: %v", lang, err)
		}
	}
}
