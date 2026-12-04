package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/BaptisteTellier/autodeploy-desktop/internal/config"
)

// The helpers below come from autodeploy-web's deploy_handlers.go and
// console_handlers.go, which desktop does not ship (no deployment half). Only
// the parts the build side uses are kept.

// outputSummary describes a built output folder (search results).
type outputSummary struct {
	JobID     string `json:"job_id"`
	Name      string `json:"name"`
	ISOFile   string `json:"iso_file"`
	CfgFile   string `json:"cfg_file"`
	Seed      bool   `json:"seed"`      // configuration disk output (cloud-init seed)
	SeedFile  string `json:"seed_file"` // <Hostname>_seed.iso
	Appliance string `json:"appliance"`
	Hostname  string `json:"hostname"`
	Network   string `json:"network"`
}

// loadOutputMeta reads an output folder's job-config.json and locates its ISO
// and kickstart .cfg files, or its configuration disk for a seed output (then
// isoFile is "" and seedFile = cfg.SeedISO reduced to a bare name).
func loadOutputMeta(dir string) (cfg config.Config, m config.Method, isoFile, cfgFile, seedFile string, ok bool) {
	raw, err := os.ReadFile(filepath.Join(dir, jobConfigName))
	if err != nil {
		return config.Config{}, 0, "", "", "", false
	}
	cfg, err = config.DecodeDetected(raw)
	if err != nil {
		return config.Config{}, 0, "", "", "", false
	}
	m = cfg.Method()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return config.Config{}, 0, "", "", "", false
	}
	if m == config.MethodSeed {
		seedFile = filepath.Base(cfg.SeedISO)
		if seedFile == "." || strings.ToLower(filepath.Ext(seedFile)) != ".iso" {
			seedFile = ""
		} else if _, err := os.Stat(filepath.Join(dir, seedFile)); err != nil {
			seedFile = "" // the file was deleted from the output page
		}
		return cfg, m, "", "", seedFile, true
	}
	// VSA kickstart is always vbr-ks.cfg; all VIA variants use proxy-ks.cfg.
	wantCfg := map[string]string{
		"VSA":      "vbr-ks.cfg",
		"VIA":      "proxy-ks.cfg",
		"VIAHR":    "proxy-ks.cfg",
		"VIAiscsi": "proxy-ks.cfg",
	}[cfg.ApplianceType]
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".iso":
			if isoFile == "" {
				isoFile = e.Name()
			}
		case ".cfg":
			name := e.Name()
			if wantCfg != "" {
				if strings.EqualFold(name, wantCfg) {
					cfgFile = name
				}
			} else if cfgFile == "" && !strings.HasPrefix(strings.ToLower(name), "grub") {
				cfgFile = name
			}
		}
	}
	return cfg, m, isoFile, cfgFile, "", true
}

// listOutputs returns every output folder that has a config and an ISO, a
// kickstart .cfg or a seed file.
func (s *Server) listOutputs() []outputSummary {
	base := filepath.Join(s.deps.DataDir, "output")
	entries, _ := os.ReadDir(base)
	var out []outputSummary
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(base, e.Name())
		c, m, iso, cfgFile, seedFile, ok := loadOutputMeta(dir)
		if !ok || (iso == "" && cfgFile == "" && seedFile == "") {
			continue
		}
		net := "DHCP"
		if !c.UseDHCP {
			net = c.StaticIP
		}
		out = append(out, outputSummary{
			JobID:     e.Name(),
			Name:      friendlyJobName(dir, e.Name()),
			ISOFile:   iso,
			CfgFile:   cfgFile,
			Seed:      m == config.MethodSeed,
			SeedFile:  seedFile,
			Appliance: c.ApplianceType,
			Hostname:  c.Hostname,
			Network:   net,
		})
	}
	return out
}

// writeJSONStatus writes a JSON-encoded value with the given HTTP status code.
func writeJSONStatus(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// loadOutputConfig is loadOutputMeta without the method and the seed file.
func loadOutputConfig(dir string) (cfg config.Config, isoFile, cfgFile string, ok bool) {
	cfg, _, isoFile, cfgFile, _, ok = loadOutputMeta(dir)
	return cfg, isoFile, cfgFile, ok
}
