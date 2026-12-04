package server

import (
	"html/template"
	"io/fs"
	"net/http"

	"github.com/BaptisteTellier/autodeploy-desktop/internal/config"
	"github.com/BaptisteTellier/autodeploy-desktop/internal/job"
)

// Deps bundles everything a handler may need.
type Deps struct {
	Version       string
	Commit        string // short git SHA baked at build time ("" for dev builds)
	BuildDate     string // build timestamp baked at build time ("" for dev builds)
	DataDir       string
	AutodeployDir string
	SettingsPath  string // path to settings.json on disk
	Store         *config.Store
	JobManager    *job.Manager

	// Auth (single-admin session auth). AuthDisabled turns it off entirely
	// (desktop default: bound to 127.0.0.1). The password may be
	// pre-provisioned headlessly via AdminPasswordHash (bcrypt) or, less
	// securely, AdminPassword (plaintext, hashed at startup).
	AuthDisabled      bool
	AdminPasswordHash string
	AdminPassword     string

	// QuitFunc, when non-nil, is called by POST /quit to initiate graceful shutdown.
	QuitFunc func()
}

type Server struct {
	deps      Deps
	templates map[string]map[string]*template.Template // lang → page-name → template
	static    fs.FS
	auth      *authManager  // single-admin session auth (nil-safe when disabled)
	seedCache seedGateCache // start-up and key-list check of the script in use (D14)
}

func New(d Deps) *Server {
	staticSub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	s := &Server{
		deps:      d,
		templates: parseTemplates(),
		static:    noMarkdownNoDirFS{fsys: staticSub},
		auth:      newAuthManager(d.DataDir, d.AuthDisabled, d.AdminPasswordHash, d.AdminPassword),
	}
	s.logSeedGate()
	return s
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /admin", s.handleAdmin)
	mux.HandleFunc("POST /admin/settings", s.handleAdminSettings)
	mux.HandleFunc("POST /admin/autodeploy/update", s.handleAdminUpdatePS1)
	mux.HandleFunc("POST /admin/autodeploy/upload", s.handleAdminUploadPS1)
	mux.HandleFunc("DELETE /admin/autodeploy/reset", s.handleAdminResetPS1)

	mux.HandleFunc("GET /lang/{code}", s.handleSetLang)
	mux.HandleFunc("GET /wizard", s.handleWizard)
	mux.HandleFunc("GET /mode/{mode}", s.handleSetMode)

	mux.HandleFunc("GET /search", s.handleSearch)

	// GET /{$} matches "/" only: unknown paths get 404, never the dashboard.
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /new", s.handleNewJob)

	mux.HandleFunc("POST /jobs", s.handleCreateJob)
	mux.HandleFunc("GET /jobs", s.handleListJobs)
	mux.HandleFunc("GET /builds", s.handleListBuilds)
	mux.HandleFunc("GET /media", s.handleMedia)
	mux.HandleFunc("GET /library/templates", s.handleTemplatesPage)
	mux.HandleFunc("GET /jobs/{id}", s.handleJobDetail)
	mux.HandleFunc("GET /jobs/{id}/stream", s.handleJobStream)
	mux.HandleFunc("GET /jobs/{id}/download", s.handleJobDownload)
	mux.HandleFunc("DELETE /jobs/{id}", s.handleDeleteJob)
	mux.HandleFunc("POST /jobs/{id}/cancel", s.handleJobCancel)

	mux.HandleFunc("GET /configs", s.handleListConfigs)
	mux.HandleFunc("POST /configs", s.handleSaveConfig)
	mux.HandleFunc("GET /configs/{name}", s.handleLoadConfig)
	mux.HandleFunc("DELETE /configs/{name}", s.handleDeleteConfig)

	mux.HandleFunc("GET /library/{kind}", s.handleListLibrary)

	// Workspace = /data/iso (all files: source ISOs, generated cfg/logs)
	mux.HandleFunc("GET /media/workspace", s.handleMediaWorkspace)
	mux.HandleFunc("POST /media/workspace/upload", s.handleUploadWorkspace)
	mux.HandleFunc("GET /media/workspace/{name}/download", s.handleWorkspaceDownload)
	mux.HandleFunc("GET /media/workspace/{name}/content", s.handleWorkspaceContent)

	// Output = /data/output/{jobID}/ (per-job folders)
	mux.HandleFunc("GET /media/output", s.handleMediaOutput)
	mux.HandleFunc("GET /media/output/{jobid}", s.handleMediaOutputJob)
	mux.HandleFunc("DELETE /media/output/{jobid}", s.handleDeleteOutputJob)
	mux.HandleFunc("GET /media/output/{jobid}/{name}/download", s.handleOutputJobDownload)
	mux.HandleFunc("GET /media/output/{jobid}/{name}/content", s.handleOutputJobContent)
	mux.HandleFunc("DELETE /media/output/{jobid}/{name}", s.handleDeleteOutputJobFile)

	// Licenses
	mux.HandleFunc("GET /media/license", s.handleMediaLicense)
	mux.HandleFunc("POST /media/license/upload", s.handleUploadLicense)

	// Generic delete/rename for workspace + license
	mux.HandleFunc("DELETE /media/{kind}/{name}", s.handleDeleteMediaFile)
	mux.HandleFunc("POST /media/{kind}/{name}/rename", s.handleRenameMediaFile)

	// Desktop-only endpoints
	mux.HandleFunc("POST /pick/iso", s.handlePickISO)
	mux.HandleFunc("POST /open/output/{job}", s.handleOpenOutput)
	mux.HandleFunc("POST /quit", s.handleQuit)

	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(s.static))))

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Auth (session login + first-run setup). These paths are on the middleware
	// allow-list (see authPublic).
	mux.HandleFunc("GET /login", s.handleLogin)
	mux.HandleFunc("POST /login", s.handleLogin)
	mux.HandleFunc("GET /setup", s.handleSetup)
	mux.HandleFunc("POST /setup", s.handleSetup)
	mux.HandleFunc("POST /logout", s.handleLogout)

	// Order: log → recover → reject ambiguous encodings → security headers →
	// cross-origin (CSRF) protection → session check → router.
	return logging(recover_(pathGuard(securityHeaders(
		http.NewCrossOriginProtection().Handler(s.requireAuth(mux))))))
}
