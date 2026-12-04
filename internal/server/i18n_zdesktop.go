package server

// Desktop wording overrides. Unlike i18n_desktop.go (which only adds missing
// keys), these replace texts shared with autodeploy-web that mention the
// deployment half, which desktop does not ship. The file name sorts last so
// this init runs after every other translation file's init.
func init() {
	for lang, m := range map[string]map[string]string{
		"en": {
			"form.seed_no_monitoring": "Node exporter and syslog are not part of the configuration disk. Configure them on the appliance after deployment.",
			"form.temp_password_note": "The administrator must change this password at the first sign-in.",
			"dash.sub_launch":         "Build Veeam appliance install media on this PC: a configuration disk or a patched ISO.",
			"journey.next_build":      "The media is ready. Open the output folder, then attach it to the appliance VM on your hypervisor.",
			"tpl.intro":               "Every saved build template (wizard and expert form) and the shipped examples. Click a name to open it in its form.",
			"wiz.step0.legacy_why":    "A patched copy of the Veeam ISO, one per node.",
		},
		"fr": {
			"form.seed_no_monitoring": "Node exporter et syslog ne font pas partie du disque de configuration. Configurez-les sur l'appliance après le déploiement.",
			"form.temp_password_note": "L'administrateur devra changer ce mot de passe à la première connexion.",
			"dash.sub_launch":         "Construisez sur ce PC le média d'installation d'une appliance Veeam : un disque de configuration ou une ISO patchée.",
			"journey.next_build":      "Le média est prêt. Ouvrez le dossier de sortie, puis attachez-le à la VM de l'appliance sur votre hyperviseur.",
			"tpl.intro":               "Tous les modèles de construction enregistrés (assistant et formulaire expert) et les exemples fournis. Cliquez sur un nom pour l'ouvrir dans son formulaire.",
			"wiz.step0.legacy_why":    "Une copie patchée de l'ISO Veeam, une par nœud.",
		},
	} {
		if dst, ok := translations[lang]; ok {
			for k, v := range m {
				dst[k] = v
			}
		}
	}
}
