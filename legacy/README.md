# Legacy method: patched Veeam ISO

> ⚠️ **Legacy.** This page documents the patched-ISO method (`"LegacyISOPatch": true`). It still works and stays available for builds **older than Veeam 13.2.0.193**, and for the features the Veeam answer file cannot express. For Veeam 13.2.0.193 and later, use the default **configuration disk** method described in the [main README](../README.md).

The patched-ISO logic itself lives in [autodeploy.ps1](https://github.com/BaptisteTellier/autodeploy): see its [legacy README](https://github.com/BaptisteTellier/autodeploy/blob/main/legacy/README.md) for every key.

## How to build a patched ISO

1. In the **Guided wizard** or the **expert form**, answer **Legacy pre-13.2 (patched ISO)** to *Which Veeam version will you install?*
2. Click **Browse…** and point to your Veeam source ISO (15–20 GB). It is read in place and never modified: the script copies it before patching. You can also drop ISOs into `data\iso\` and pick them from the list.
3. Fill in the configuration steps and start the build.
4. The customised ISO and its kickstart `.cfg` files land in `data\output\<build id>\`. Boot the appliance VM from that ISO.

## Features only available with the patched ISO

- Custom output name, in-place patching and backup copy (`OutputISO`, `InPlace`, `CreateBackup`)
- Kickstart files only, without writing an ISO (`CFGOnly`)
- GRUB menu timeout (`GrubTimeout`)
- Regional keyboard and timezone (`KeyboardLayout`, `Timezone`)
- Custom `/etc/hosts` entries (`HostsEntries`)
- (optional) node_exporter (`NodeExporter`, `NodeExporterTLSEnabled`)
- (optional) Service Provider (VCSP) integration (`VCSP*`)
- (optional) VBR tuning such as a Syslog server (`SyslogServer`)
- Debug mode (`Debug`)

## Data folders used by this method

| Folder | Purpose |
|---|---|
| `data\iso\` | Optional drop folder for Veeam source ISOs (read in place, never copied by the app). |
| `data\output\` | One subfolder per build with the customised ISO, its `.cfg` files and the build log. |
| `data\license\` | Veeam `.lic` files, needed when *LicenseVBRTune* is enabled. |
