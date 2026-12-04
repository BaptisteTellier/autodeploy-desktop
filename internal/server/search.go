package server

import (
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

type searchResult struct {
	Type     string `json:"type"`
	Icon     string `json:"icon"`
	Label    string `json:"label"`
	Sublabel string `json:"sublabel"`
	URL      string `json:"url"`
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	results := []searchResult{}
	if q == "" {
		writeJSON(w, results)
		return
	}

	lang := langFromRequest(r)
	contains := func(field string) bool {
		return strings.Contains(strings.ToLower(field), q)
	}

	// 1. ISO templates (config.Store)
	if isoPresets, err := s.deps.Store.List(); err == nil {
		for _, p := range isoPresets {
			if contains(p.Name) {
				results = append(results, searchResult{
					Type:     "iso_template",
					Icon:     "description",
					Label:    p.Name,
					Sublabel: translate(lang, "search.type.iso_template"),
					URL:      "/new?preset=" + url.QueryEscape(p.Name),
				})
			}
			if len(results) >= 25 {
				writeJSON(w, results)
				return
			}
		}
	}

	// 2. Builds: by id prefix, hostname or appliance type. Running and failed
	// jobs come from the job manager; finished outputs from the output folders.
	seen := map[string]bool{}
	addBuild := func(id, appliance, hostname, net string) bool {
		if id == "" || seen[id] {
			return false
		}
		if !strings.HasPrefix(strings.ToLower(id), q) && !contains(hostname) {
			return false
		}
		seen[id] = true
		var parts []string
		for _, p := range []string{appliance, hostname, net} {
			if p = strings.TrimSpace(p); p != "" {
				parts = append(parts, p)
			}
		}
		results = append(results, searchResult{
			Type:     "build",
			Icon:     "history",
			Label:    id[:min(8, len(id))] + " · " + strings.Join(parts, " - "),
			Sublabel: translate(lang, "search.type.build"),
			URL:      "/jobs/" + id,
		})
		return len(results) >= 25
	}
	for _, o := range s.listOutputs() {
		if addBuild(o.JobID, o.Appliance, o.Hostname, o.Network) {
			writeJSON(w, results)
			return
		}
	}
	if s.deps.JobManager != nil {
		for _, j := range s.deps.JobManager.List() {
			if addBuild(j.ID, j.Appliance, j.Hostname, "") {
				writeJSON(w, results)
				return
			}
		}
	}

	// 3. Workspace ISOs
	for _, name := range listDir(filepath.Join(s.deps.DataDir, "iso"), []string{".iso"}) {
		if contains(name) {
			results = append(results, searchResult{
				Type:     "iso",
				Icon:     "album",
				Label:    name,
				Sublabel: translate(lang, "search.type.iso"),
				URL:      "/media/workspace",
			})
		}
		if len(results) >= 25 {
			writeJSON(w, results)
			return
		}
	}

	// 4. License files
	for _, name := range listDir(filepath.Join(s.deps.DataDir, "license"), []string{".lic"}) {
		if contains(name) {
			results = append(results, searchResult{
				Type:     "license",
				Icon:     "key",
				Label:    name,
				Sublabel: translate(lang, "search.type.license"),
				URL:      "/media/license",
			})
		}
		if len(results) >= 25 {
			writeJSON(w, results)
			return
		}
	}

	writeJSON(w, results)
}
