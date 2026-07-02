package server

// Desktop-only i18n keys (Windows portable build). They are added here (rather
// than inline in i18n.go) so they can never collide with keys already written
// into the main maps: addDesktopKeys only sets a key when it is not already
// present. Added to both en and fr for full parity.
func init() {
	addDesktopKeys("en", desktopEN)
	addDesktopKeys("fr", desktopFR)
}

func addDesktopKeys(lang string, m map[string]string) {
	dst, ok := translations[lang]
	if !ok {
		return
	}
	for k, v := range m {
		if _, exists := dst[k]; !exists {
			dst[k] = v
		}
	}
}

var desktopEN = map[string]string{
	"shell.nav.quit":       "Quit",
	"job.gone.title":       "This job is no longer available",
	"job.gone.body":        "The job history was cleared or this job was removed. Any files it generated are still on disk.",
	"job.gone.view_output": "View output files",
	"job.gone.back":        "Back to jobs",
	"outjob.open_folder":   "Open folder",
	"wiz.iso_browse":       "Browse…",
}

var desktopFR = map[string]string{
	"shell.nav.quit":       "Quitter",
	"job.gone.title":       "Ce job n'est plus disponible",
	"job.gone.body":        "L'historique de ce job a été effacé ou le job a été supprimé. Les fichiers générés restent présents sur le disque.",
	"job.gone.view_output": "Voir les fichiers de sortie",
	"job.gone.back":        "Retour aux jobs",
	"outjob.open_folder":   "Ouvrir le dossier",
	"wiz.iso_browse":       "Parcourir…",
}
