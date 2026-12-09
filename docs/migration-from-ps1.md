# Migrating from autodeploy.ps1 (CLI) to autodeploy-desktop

If you already use [autodeploy.ps1](https://github.com/BaptisteTellier/autodeploy)
with JSON configs, the migration is a no-op:

1. Extract and run `autodeploy-desktop.exe` (see [README](../README.md#quick-start)).
2. Switch from the wizard to the expert **New job** form.
3. Click **⬆️ Import JSON**, pick your existing `production-config.json`.
4. The form is preloaded with every field. Submit.

Dropping the `.json` file straight into `data\configs\` also works — it then
appears in the **Load preset** dropdown.

## What is unchanged

- The set of JSON keys is **identical** — the app consumes the same schema as
  the upstream PS1, pinned at **v2.11** (including the configuration-disk keys
  `LegacyISOPatch`, `SeedISO`, `MacAddress`, `InterfaceName`, `Users`, plus `HostsEntries`, `ExternalManagersInstallation*`,
  `HighAvailability*`, `NodeExporterTLSEnabled` and `VIASingleDisk`, and the
  `VSA` / `VIA` / `VIAiscsi` / `VIAHR` appliance types).
- The output ISO is what you would get running the PS1 locally with the same
  JSON — it is literally the same `autodeploy.ps1`, run by the bundled
  PowerShell 7.
- Side folders (`license\`, `conf\`) work the same way. Put your files in
  `data\license\` and `data\conf\`; the runner exposes them to the script
  under their bare names, exactly as if they sat next to the ISO.

## What is different

| Topic | CLI | Desktop app |
|---|---|---|
| Prerequisites | PowerShell 7 + WSL with xorriso installed | none — pwsh, xorriso and the `wsl` shim are all in the zip |
| Where you run | any folder with the script | the extracted bundle folder |
| How you point at the ISO | put it next to the script | **Browse…** to it anywhere on disk, or drop it in `data\iso\` |
| How you give the config | `-ConfigFile production.json` | guided wizard, expert form, or import JSON |
| How you read logs | tail `ISO_Customization.log` | live log in the window (SSE), kept in history |
| Where the customised ISO lands | same directory as the source | `data\output\<job id>\` |
| Secrets in logs | written as-is | scrubbed by regex before display and storage |

Because the bundle carries its own xorriso, you do **not** need WSL — even
though the script still calls `wsl xorriso …` on Windows. `bin\wsl.exe` is a
shim that forwards those calls to `runtime\usr\bin\xorriso.exe`; it sits ahead
of the real `wsl.exe` on the child process `PATH`.

## Round-trip: desktop → CLI

The **⬇️ Export JSON** button produces a file the original PS1 runs unchanged:

```powershell
.\autodeploy.ps1 -ConfigFile exported-from-desktop.json
```

No conversion needed, in either direction.

## Edge cases

- **`CFGOnly=true`** still works: the PS1 writes the `.cfg` files instead of
  producing an ISO, and they are collected into `data\output\<job id>\`.
  Useful for piping into Packer.
- **`InPlace=true`** modifies the source ISO directly. It works, but prefer
  `false` so your source stays clean — the app never copies the source ISO
  itself, so an in-place run is genuinely destructive.
- **`Debug=true`** still enables root + SSH on the appliance. The UI warns
  about it but does not block it.
- **Custom PS1**: to run a version other than the pinned one, drop it at
  `data\autodeploy\autodeploy.ps1`. The runner uses that file when present.
