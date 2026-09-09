# Deployment

`autodeploy-desktop` is a portable folder, not a service. There is nothing to
install, nothing to configure and no port to expose — the HTTP server binds
`127.0.0.1` on an ephemeral port and is reachable only from the machine it
runs on.

## Installing

1. Download `autodeploy-desktop-<version>-win-x64.zip` from the
   [Releases](https://github.com/BaptisteTellier/autodeploy-desktop/releases) page.
2. Extract it anywhere the current user can write — e.g. `C:\Tools\autodeploy-desktop\`.
   A network share or a synced folder (OneDrive, Dropbox) works but will be
   slow: builds write tens of GB through `data\work\`.
3. Run `autodeploy-desktop.exe`.

`data\` is created on first launch next to the executable. To put it
elsewhere (a fast local SSD, say), set `DATA_DIR` before launching:

```powershell
$env:DATA_DIR = 'D:\autodeploy-data'
.\autodeploy-desktop.exe
```

### Windows SmartScreen

The executable is not code-signed, so SmartScreen shows "Windows protected
your PC" on first run. **More info → Run anyway.** Builds are produced in
GitHub Actions from this repository — see
[.github/workflows/build.yml](../.github/workflows/build.yml) and the
SHA-256 published with each release.

### WebView2

The UI renders in the WebView2 runtime, which ships with Windows 11 and most
Windows 10 installs. If it is missing, the app logs a warning and opens the
wizard in the default browser instead — everything still works.

## Environment overrides

All optional; defaults are chosen so the bundle just works.

| Variable | Default | Purpose |
|---|---|---|
| `DATA_DIR` | `<exe dir>\data` | Where ISOs, output, presets and `jobs.db` live |
| `AUTODEPLOY_DIR` | `<exe dir>\autodeploy` | Folder holding the pinned `autodeploy.ps1` |
| `PWSH_EXE` | `<exe dir>\pwsh\pwsh.exe` | PowerShell 7 binary to run the PS1 with |
| `PS_SCRIPT` | `autodeploy.ps1` | Script name inside `AUTODEPLOY_DIR` |
| `WORKER_CONCURRENCY` | `1` | Parallel builds. Raise only if `data\` has the IOPS |
| `AUTH_DISABLED` | `1` | Set to `0` to require the shared upstream login |
| `ADMIN_PASSWORD_HASH` | — | bcrypt hash, used when `AUTH_DISABLED=0` |

## Sizing

- **Disk**: the source ISO is read in place and never copied by the app, but
  the PS1 makes its own working copy. Budget roughly **2× the ISO size free
  under `data\`** — about 60 GB for a 20 GB Veeam ISO.
- **RAM**: 1–2 GB. xorriso is I/O bound, not memory bound.
- **CPU**: any modern dual-core is fine for one build at a time.
- Antivirus real-time scanning on `data\work\` is the single biggest cause of
  slow builds. Excluding that folder typically halves build time.

## Updating

Download the newer zip and extract it over the old folder, or extract it
fresh and copy your `data\` across. Nothing is written outside the bundle
folder, so there is no uninstall step — delete the folder.

Each release bakes in a pinned copy of `autodeploy.ps1` (see
`autodeploy\.pinned-version`). To try a different PS1 without rebuilding,
drop it at `data\autodeploy\autodeploy.ps1` — the runner prefers that file
over the bundled one when it exists.

## Backups

Worth backing up:

- `data\configs\` — your saved JSON presets.
- `data\output\` — generated ISOs, if regenerating them is inconvenient.
- `data\settings.json` — UI settings.

Everything else is either user-provided (`data\iso\`, `data\license\`,
`data\conf\`) or disposable (`data\work\` is wiped on every launch,
`data\jobs.db` is history only).

> Presets and generated `.cfg` files contain appliance passwords and MFA
> secrets in cleartext. Back them up somewhere you would be comfortable
> storing credentials.
