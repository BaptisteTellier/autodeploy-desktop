## What's New (autodeploy v2.9)

**Custom `/etc/hosts` entries** — ships with [autodeploy v2.9](https://github.com/BaptisteTellier/autodeploy). In the **Guided wizard** or the **New ISO job** form, the network section now has an *Extra /etc/hosts entries* box: one `<ip> <name> [alias...]` line per entry, comment lines (`# ...`) allowed. They are **appended** to the appliance's `/etc/hosts`, so the stock `localhost` / `::1` lines survive. Leave it empty and the file is untouched. (Patched-ISO method only: see [legacy/README.md](../legacy/README.md).)

**Also in v2.9** — `CFGOnly` no longer rewrites your source ISO. The extraction step used to open the image read-write and commit a new session on exit, appending ~2.5 MiB to the original on every config-only run.
