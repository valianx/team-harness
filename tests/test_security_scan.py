#!/usr/bin/env python3
# tests/test_security_scan.py
# Suite 12 — security self-scan (wrapper).
#
# The canonical scanner ships with the audit-security skill so installed
# runtimes (Codex package, opencode config root) can run it without a repo
# checkout. This wrapper preserves the historical repo entry point.

import runpy
import subprocess
import sys
import tempfile
from pathlib import Path

SCANNER = (
    Path(__file__).resolve().parent.parent
    / "skills" / "audit-security" / "scripts" / "security_scan.py"
)

if not SCANNER.is_file():
    sys.exit(f"scanner not found: {SCANNER}")

def check_package_scope():
    marker = "AKIA" + "A" * 16
    with tempfile.TemporaryDirectory() as directory:
        root = Path(directory)
        def scan():
            return subprocess.run([sys.executable, str(SCANNER), "--root", directory],
                                  capture_output=True, text=True)

        (root / "references/_shared").mkdir(parents=True)
        demo = root / "installer-assets/pi-skills/demo"
        demo.mkdir(parents=True)
        (demo / "pi.md").write_text(marker)
        pi = scan()
        assert pi.returncode == 1 and "pi.md" in pi.stdout and marker not in pi.stdout

        for name in ("th-references/agents/_shared", "skills/other", "skills/demo", "hooks"):
            (root / name).mkdir(parents=True)
        (root / "skills/other/SKILL.md").write_text(marker)
        (root / "hooks/other.sh").write_text(marker)
        (root / "skills/demo/SKILL.md").write_text(
            '---\nname: demo\nmetadata:\n  team-harness/config: "settings"\n---\n'
        )
        clean = scan()
        assert clean.returncode == 0, clean.stdout + clean.stderr
        (root / "skills/demo/example.md").write_text(marker)
        managed = scan()
        assert managed.returncode == 1 and "example.md" in managed.stdout


check_package_scope()
runpy.run_path(str(SCANNER), run_name="__main__")
