# Architecture

`autodeploy-desktop` is a portable Windows wrapper around the existing
PowerShell tool [BaptisteTellier/autodeploy](https://github.com/BaptisteTellier/autodeploy)
(currently **v2.8**). It does **not** re-implement any of the kickstart /
GRUB / xorriso logic — it renders a JSON config and runs the PS1 against it.

The web UI is shared with [`autodeploy-web`](https://github.com/BaptisteTellier/autodeploy-web):
the `internal/server`, `internal/config` and `internal/job` packages are kept
in sync with that project, minus the deployment (hypervisor / VM provisioning)
half, which desktop deliberately excludes.

## Portable bundle layout

Everything ships in one folder — no installer, no Docker, no WSL, no system
PowerShell. Paths are resolved relative to the executable.

```
<bundle>/
  ├── autodeploy-desktop.exe        Go binary: HTTP server + WebView2 window
  ├── WebView2Loader.dll            optional — falls back to the default browser
  ├── pwsh/pwsh.exe                 PowerShell 7.4.x portable (win-x64)
  ├── runtime/usr/bin/              MSYS2 minimal subtree: xorriso.exe, rsync.exe,
  │                                 bash.exe, msys-2.0.dll + DLL closure
  ├── runtime/etc/fstab             maps C: → /mnt/c … Z: → /mnt/z (WSL convention)
  ├── bin/wsl.exe                   shim: forwards `wsl <cmd> …` → runtime/usr/bin/<cmd>.exe
  ├── autodeploy/
  │     ├── autodeploy.ps1          pinned copy baked into the release
  │     └── .pinned-version         tag/branch it was fetched from
  └── data/                         created on first launch
        ├── iso/                    optional drop folder for source ISOs
        ├── output/<jobID>/         generated ISOs + .cfg files
        ├── license/                .lic files
        ├── conf/                   unattended.xml, .bco, …
        ├── configs/                saved JSON presets
        ├── work/                   per-job staging (wiped on every launch)
        ├── jobs.db                 SQLite job history
        ├── settings.json           user settings (max history, …)
        └── autodeploy-desktop.log  application log
```

At startup `main` prepends `bin/`, `runtime/usr/bin/` and `pwsh/` to `PATH`
for every child process, so the bundled tools always win over anything the
user happens to have installed.

## Process model

```
autodeploy-desktop.exe
  ├── http.Server on 127.0.0.1:<ephemeral port>   (never binds a routable address)
  └── WebView2 window pointed at http://127.0.0.1:<port>/wizard
        └── falls back to the default browser when WebView2 is absent
```

The window and the server live in the same process. Closing the window (or
`POST /quit`) terminates the WebView2 event loop and shuts the server down.

## Request flow (POST /jobs)

```
browser POST /jobs (form)
       │
       ▼
handlers.handleCreateJob
  │  configFromForm  ────▶ config.Config (Go struct)
  │  config.Validate ────▶ ValidationErrors? → re-render form
  │  jobManager.Submit ──▶ config written to data/configs/.jobs/<id>.json
  │         │
  │         ▼  (goroutine, semaphore-gated)
  │  job.Runner.Run
  │     ├── mkdir data/work/<jobID>                     ← cwd for the PS1
  │     ├── stage autodeploy.ps1 + the job config into it
  │     ├── junction (or copy) license/ and conf/ in under their bare names
  │     ├── exec pwsh.exe -File autodeploy.ps1 -ConfigFile .job-<id>.json
  │     │      └── PS1 calls `wsl xorriso …` → bin/wsl.exe → runtime xorriso.exe
  │     ├── stream stdout/stderr → job.AppendLine (secrets scrubbed)
  │     ├── move every produced file → data/output/<jobID>/
  │     └── rm -rf data/work/<jobID>
       │
       ▼
303 redirect → /jobs/<id>
       │
       ▼
browser opens SSE /jobs/<id>/stream → live log
browser fetches /jobs/<id>/download → ISO (http.ServeContent, sendfile)
```

The source ISO is **never copied by the runner**. The config carries its
absolute path and the PS1 does its own `Copy-Item`, so a 15–20 GB ISO is read
in place.

## The wsl shim

`autodeploy.ps1` has no native xorriso on Windows, so it invokes
`& wsl xorriso <args…>` — as an argument array since v2.8, which means no
shell parses the command line and paths with spaces survive intact.

`bin/wsl.exe` (built from `cmd/wslshim`) sits ahead of the real
`C:\Windows\System32\wsl.exe` on `PATH` and:

- answers WSL management probes (`--version`, `--list`, `--status`,
  `--shutdown`, …) with no-op success, so the PS1's environment checks pass
  without a WSL installation;
- emulates `echo` and `which` in-process, which is all
  `Test-Prerequisites` needs (`wsl echo "test"`, `wsl which xorriso`) —
  the minimal MSYS2 subtree ships no coreutils;
- forwards anything else to `runtime\usr\bin\<cmd>.exe` with `MSYSTEM=MSYS`,
  `CHERE_INVOKING=1` and the runtime bin on `PATH`, so `/mnt/<drive>` paths
  resolve through `runtime\etc\fstab`.

## Concurrency and persistence

- One job runner per goroutine, gated by a buffered channel sized at
  `WORKER_CONCURRENCY` (default **1**).
- Subscribers (SSE clients) receive lines via non-blocking sends — a slow
  consumer drops lines rather than stalling the runner.
- Job history is persisted in `data/jobs.db` via `modernc.org/sqlite`
  (pure Go — no cgo, no external DLL), trimmed to `settings.MaxHistory`
  completed jobs (default 50). If the store fails to open, the manager falls
  back to in-memory only and the app still starts.
- Saved presets in `data/configs/` and produced ISOs in `data/output/`
  survive restarts regardless.

## Why we don't port the PS1 logic to Go

1. The PS1 is the authoritative source of behaviour. Re-implementing it
   means two sources of truth that drift apart.
2. The bundle pins a copy of `autodeploy.ps1` at build time, so tracking a
   new upstream release is a rebuild, not a porting exercise.
3. The PS1 already deals with Veeam-specific quirks (build differences,
   GRUB regex, init wizard timing, isohybrid boot records) that we would
   otherwise have to reverse-engineer.

## Security notes

- **The server binds `127.0.0.1` on an ephemeral port only.** There is no LAN
  toggle and no network kickstart (`inst.ks=`) route — both were removed by
  design for desktop use.
- Authentication is **off by default** (`AUTH_DISABLED=1`), because the
  listener is unreachable from off-box and the app runs as the logged-in
  user. Set `AUTH_DISABLED=0` plus `ADMIN_PASSWORD_HASH` to turn the shared
  upstream login on.
- Passwords / MFA secrets pass through to the PS1 unmodified. The runner
  scrubs them from captured log lines by regex before they reach SSE, the
  in-memory ring buffer or `jobs.db`.
- Saved presets and the generated `.cfg` files contain credentials in
  cleartext — treat `data\configs\` and `data\output\` as sensitive.
- Nothing needs administrator rights: the runner uses directory junctions
  rather than symlinks precisely so it works as a standard user.
