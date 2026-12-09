# autodeploy-desktop

> Portable Windows desktop application for building Veeam Software Appliance install media (configuration disks and patched ISOs) — no Docker, no WSL, no installation required.

[![CI](https://github.com/BaptisteTellier/autodeploy-desktop/actions/workflows/ci.yml/badge.svg)](https://github.com/BaptisteTellier/autodeploy-desktop/actions/workflows/ci.yml)
[![Veeam](https://img.shields.io/badge/Veeam-v13.2-00B336.svg)](https://www.veeam.com/)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

---

## What it does

`autodeploy-desktop` packages [`autodeploy.ps1`](https://github.com/BaptisteTellier/autodeploy) (**v2.11**) in a **single portable folder** for Windows. Extract the zip, double-click the exe, follow the wizard, and get your install media in `data\output\`:

- **Configuration disk** (recommended, Veeam 13.2.0.193 or later) — a small `<hostname>_seed.iso` (cloud-init `cidata` volume). Attach it as a second CD next to the **original, unmodified** Veeam ISO: the installer finds it at boot and runs unattended. No source ISO is needed to build it.
- **Patched ISO** (legacy) — the original ISO rebuilt with the kickstart and GRUB entries baked in, for older builds: see [legacy/README.md](legacy/README.md).

Everything needed to run is included in the zip:

- **autodeploy-desktop.exe** — local HTTP server + embedded WebView2 window.
- **pwsh/** — PowerShell 7.4.x portable (official Microsoft win-x64 zip, no installation needed).
- **runtime/** — MSYS2 portable minimal subtree: `xorriso.exe`, `rsync.exe`, `bash.exe`, `msys-2.0.dll`, and all transitive DLLs.
- **bin/wsl.exe** — Go shim that intercepts `wsl xorriso …` calls from the PS1 and forwards them to the bundled runtime.
- **autodeploy/autodeploy.ps1** — pinned copy of the PowerShell script baked into the bundle.
- **data/** — created on first launch: `iso/`, `output/`, `license/`, `configs/`, `work/`, plus `jobs.db` (job history) and `settings.json`.

---

## What's New

**Timezone and /etc/hosts entries in configuration-disk builds (experimental)** — ships with [autodeploy v2.11](https://github.com/BaptisteTellier/autodeploy). The wizard and the expert form now offer **Timezone** and **Extra /etc/hosts entries** for configuration-disk builds too, so one configuration works with both methods.

- The configuration disk writes the timezone as the cloud-init `timezone` key and appends the hosts lines to `/etc/hosts` with cloud-init `write_files`, between autodeploy markers. Both are outside Veeam's documented cloud-init format. Leave them empty to keep the factory values: the disk is then unchanged.
- Configuration-disk builds now need autodeploy.ps1 **2.11** or later (bundled); an older script shows the "too old" banner.

**Configuration disk (cloud-init seed) builds** — ships with [autodeploy v2.10](https://github.com/BaptisteTellier/autodeploy). Veeam 13.2.0.193 and later read their unattended answers from a small `cidata` disk, so the original ISO no longer needs to be rebuilt:

- The wizard and the expert form first ask for your **Veeam version** and pick the method: configuration disk for 13.2.0.193+, patched ISO for older builds.
- The configuration disk carries hostname, network (DHCP or static, matched to the adapter by **MAC address** or **interface name**), DNS, NTP, the Veeam admin / Security Officer accounts with MFA, extra **users and API keys**, and the licence.
- Passwords are written to the disk as **SHA-512 crypt hashes**. The output page warns that the job config next to it still holds them in clear text.
- Four ready-made **examples** (VSA DHCP, VSA static, VIA, VIA hardened repository) in **Library → Templates**.
- A banner warns when the `autodeploy.ps1` in use is too old for the configuration disk: configuration-disk builds are then refused, patched-ISO builds are not affected.

**UI refresh** (shared with [autodeploy-web](https://github.com/BaptisteTellier/autodeploy-web)) — first-run checklist on the dashboard, **Builds** history page, search by build id or hostname, in-app dialogs instead of browser pop-ups, help bubbles, tab title and favicon showing the build result, log tools.

**Hardening** — strict security headers, cross-origin request protection, rejection of ambiguous encoded paths, job outputs and configs written owner-only, and every secret of a build masked in its live log.

**Removed** — the configuration restore option (`RestoreConfig`) and the `data\conf\` folder, following their removal from autodeploy.ps1.

## What's New older are moved to [archive folder](archive/Whatsnew.md)

---

## Preview

<img width="947" height="614" alt="image" src="https://github.com/user-attachments/assets/50986659-4af4-4285-8901-8daee4ffd86f" />


---

## Quick start

1. Download `autodeploy-desktop-<version>-win-x64.zip` from the [Releases](../../releases) page.
2. Extract to any folder (e.g. `C:\Tools\autodeploy-desktop\`).
3. Double-click **autodeploy-desktop.exe**.
4. The wizard opens. Pick your Veeam version: **13.2.0.193 or later** builds a configuration disk; an older build needs the patched ISO, and on that path you click **Browse…** to point to your Veeam source ISO (15–20 GB — it is read in-place, not copied).
5. Fill in the configuration steps and start the build.
6. Watch the live build log. When the job completes, click **Open output folder**.
7. Configuration disk: create the appliance VM with the original Veeam ISO **and** the `<hostname>_seed.iso` as two CD drives, then boot it. On Proxmox (UEFI/OVMF), also put the seed CD drive in the **boot order**: otherwise the firmware hides it from the installer and GRUB stops at its menu.

### SmartScreen note

The executable is not code-signed. Windows SmartScreen may show a warning on first launch:

> "Windows protected your PC."

Click **More info**, then **Run anyway**. This is expected for an unsigned portable app. The source code is fully open and the binary is built in CI — see [.github/workflows/build.yml](.github/workflows/build.yml).

### WebView2 note

The app uses the [WebView2](https://developer.microsoft.com/en-us/microsoft-edge/webview2/) runtime, which is bundled with Windows 11 and most Windows 10 installations. If WebView2 is absent, the app automatically falls back to opening your default browser on the local wizard URL (`http://127.0.0.1:<port>/`).

---

## Portable folder layout

```
autodeploy-desktop/
├─ autodeploy-desktop.exe      # main binary: HTTP server + WebView2 window
├─ WebView2Loader.dll          # WebView2 loader (optional — fallback to browser if absent)
├─ pwsh/                       # PowerShell 7.4.x portable (win-x64)
│  └─ pwsh.exe …
├─ runtime/                    # MSYS2 portable minimal (relocatable, no install needed)
│  ├─ usr/bin/xorriso.exe
│  ├─ usr/bin/rsync.exe
│  ├─ usr/bin/bash.exe
│  ├─ usr/bin/msys-2.0.dll
│  └─ etc/fstab                # maps C: → /mnt/c … Z: → /mnt/z (WSL convention)
├─ bin/
│  └─ wsl.exe                  # shim: intercepts `wsl <cmd>` → runtime/usr/bin/<cmd>
├─ autodeploy/
│  ├─ autodeploy.ps1           # pinned copy baked into this release
│  └─ .pinned-version          # tag/branch the PS1 was fetched from
└─ data/                       # created on first launch
   ├─ iso/                     # optional: drop source ISOs here instead of browsing
   ├─ output/                  # configuration disks, customised ISOs and .cfg files
   ├─ license/                 # optional: Veeam .lic files (for LicenseVBRTune)
   ├─ configs/                 # saved JSON presets (survive app restarts)
   ├─ work/                    # temporary staging (auto-purged on launch)
   ├─ jobs.db                  # SQLite job history
   ├─ settings.json            # UI settings (max history, …)
   └─ autodeploy-desktop.log   # application log
```

---

## Data folders

| Folder | Purpose |
|---|---|
| `data\iso\` | Optional: drop Veeam source ISOs here for the wizard's file picker. Large ISOs (15–20 GB) are read in-place; they are never copied. |
| `data\output\` | Each build job creates a subfolder with its media: the `<hostname>_seed.iso` configuration disk, or the customised ISO and its `.cfg` files. |
| `data\license\` | Veeam `.lic` files — needed when *LicenseVBRTune* is enabled. |
| `data\configs\` | Named JSON presets saved from the UI. Drop PS1-compatible `.json` files here directly — they appear in the **Load preset** dropdown. |

---

## What it does not do

- **No network exposure.** The HTTP server binds strictly to `127.0.0.1`. There is no LAN toggle and no `inst.ks=` network kickstart feature (removed by design — desktop use only).
- **No authentication needed.** Because the server is localhost-only, it is accessible only to the logged-in user.
- **No job history beyond the local machine.** Job history is kept in `data\jobs.db` (SQLite) and trimmed to the most recent runs; there is no server, no sync and no telemetry.

---

## Build from source

### Prerequisites

- Go 1.25+
- PowerShell 7 (for `build-bundle.ps1` and `fetch-runtime.ps1`)
- MSYS2 installed at `C:\msys64` (or set `$env:MSYS2_ROOT`) — needed only to build the `runtime/` subtree
- Internet access (to download pwsh zip and pacman packages)

### Quick build

```powershell
# Clone
git clone https://github.com/BaptisteTellier/autodeploy-desktop
cd autodeploy-desktop

# Full portable bundle (pwsh + MSYS2 runtime + autodeploy.ps1 + zip)
.\scripts\build-bundle.ps1

# Or via Make (if you have GNU make in your PATH):
make bundle
```

The zip lands in `dist\autodeploy-desktop-<version>-win-x64.zip`.

### Build steps in detail

| Step | What happens |
|---|---|
| `scripts\build-bundle.ps1` | Orchestrates all steps below |
| `go build ./cmd/autodeploy-desktop` | Compiles the main exe (GOOS=windows GOARCH=amd64) |
| `go build ./cmd/wslshim` | Compiles the `wsl.exe` shim |
| `scripts\fetch-runtime.ps1` | Downloads PowerShell 7.4.x zip and extracts into `pwsh/`; drives MSYS2 pacman to install xorriso + rsync, computes DLL closure via ntldd/ldd, copies the minimal subtree into `runtime/` |
| autodeploy.ps1 fetch | Downloads the pinned PS1 from GitHub into `autodeploy/` |
| Zip assembly | Assembles the layout above and produces the `.zip` in `dist/` |

### Individual targets

```powershell
# Go build only (no runtime bundling)
make build

# Download/update pwsh + MSYS2 runtime only
make fetch-runtime        # or: .\scripts\fetch-runtime.ps1

# Tests + quality checks
make test
make fmt
make vet
make i18n   # EN/FR translation key parity
make tidy
```

### Pinned versions

| Component | Pin location |
|---|---|
| PowerShell 7.4.x | `$PWSH_VERSION` in `scripts\fetch-runtime.ps1` (currently **7.4.10**) |
| MSYS2 packages | Latest from pacman at fetch time; pin by hardcoding `.pkg.tar.zst` URLs for reproducibility |
| autodeploy.ps1 | `-AutodeployVersion` parameter of `build-bundle.ps1` (default: `v2.11`, configuration-disk method with timezone and hosts entries) |

---

## CI

GitHub Actions workflows:

| Workflow | Trigger | What it does |
|---|---|---|
| `ci.yml` | Push / PR | `gofmt`, `go vet`, `go test`, EN/FR i18n parity check |
| `build.yml` | Push to main/tags | Full bundle build on `windows-latest` + GitHub Release with SHA-256 |

---

## Acknowledgements

All media logic (configuration disk, kickstart, GRUB, MFA, VCSP, license) is implemented by **[BaptisteTellier/autodeploy](https://github.com/BaptisteTellier/autodeploy)**. This project is the Windows desktop packaging.

## License

MIT — see [LICENSE](LICENSE).

*Made by Baptiste TELLIER for the Veeam community.*
