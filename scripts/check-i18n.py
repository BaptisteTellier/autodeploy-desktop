#!/usr/bin/env python3
"""
check-i18n.py — Verify EN/FR translation key parity across all i18n*.go files.

Keys live in three places, all under internal/server/:
  * i18n.go          — the base map:  "en": { ... }  /  "fr": { ... }
  * i18n_reskin.go   — design-system keys:  var reskinEN = map[string]string{ ... }
  * i18n_desktop.go  — desktop-only keys:   var desktopEN = map[string]string{ ... }

Each language's effective key set is the UNION across all files (the reskin/
desktop maps are merged into the base maps at init()). This checker unions them
the same way and fails if EN and FR diverge.

Exits 0 on parity, 1 (with details) otherwise. Run in CI and locally:
    python3 scripts/check-i18n.py
"""

import re
import sys
from pathlib import Path

KEY_RE = re.compile(r'^\s*"([^"]+)":\s*"')
# Block openers, mapped to a language:
#   i18n.go        →  "en": {          /  "fr": {
#   i18n_*.go      →  var <name>EN = map[string]string{   (case-insensitive EN/FR suffix)
EN_OPENERS = (
    re.compile(r'^\s+"en":\s*\{'),
    re.compile(r'^\s*var\s+\w*[Ee][Nn]\s*=\s*map\[string\]string\{'),
)
FR_OPENERS = (
    re.compile(r'^\s+"fr":\s*\{'),
    re.compile(r'^\s*var\s+\w*[Ff][Rr]\s*=\s*map\[string\]string\{'),
)


def collect(text: str, openers) -> set[str]:
    """Collect all "key": values inside every block opened by one of *openers*.

    Line-oriented + brace-depth tracked, so it survives formatting changes and
    handles multiple blocks (one file can hold several maps).
    """
    keys: set[str] = set()
    inside = False
    depth = 0
    for line in text.splitlines():
        if not inside:
            if any(o.match(line) for o in openers):
                inside = True
                depth = 1
            continue
        depth += line.count('{') - line.count('}')
        if depth <= 0:
            inside = False
            continue
        m = KEY_RE.match(line)
        if m:
            keys.add(m.group(1))
    return keys


def main() -> int:
    server_dir = Path(__file__).parent.parent / 'internal' / 'server'
    files = sorted(server_dir.glob('i18n*.go'))
    if not files:
        print(f'ERROR: no i18n*.go found in {server_dir}', file=sys.stderr)
        return 1

    en_keys: set[str] = set()
    fr_keys: set[str] = set()
    for f in files:
        text = f.read_text(encoding='utf-8')
        en_keys |= collect(text, EN_OPENERS)
        fr_keys |= collect(text, FR_OPENERS)

    if not en_keys or not fr_keys:
        print('ERROR: could not extract keys (EN=%d, FR=%d)' % (len(en_keys), len(fr_keys)),
              file=sys.stderr)
        return 1

    missing_fr = en_keys - fr_keys
    missing_en = fr_keys - en_keys
    ok = True

    if missing_fr:
        print(f'FAIL: {len(missing_fr)} key(s) present in EN but missing from FR:')
        for k in sorted(missing_fr):
            print(f'  {k}')
        ok = False
    if missing_en:
        print(f'FAIL: {len(missing_en)} key(s) present in FR but missing from EN:')
        for k in sorted(missing_en):
            print(f'  {k}')
        ok = False

    if ok:
        print(f'OK: EN and FR are in parity ({len(en_keys)} keys each, '
              f'across {len(files)} file(s))')
        return 0

    print('\nHint: keys are split across i18n.go / i18n_reskin.go / i18n_desktop.go — '
          'add missing ones to the matching EN and FR block.', file=sys.stderr)
    return 1


if __name__ == '__main__':
    sys.exit(main())
