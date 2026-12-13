#!/usr/bin/env python3
"""Verify the Codex plugin and the preferences used by this repository."""

from __future__ import annotations

import pathlib
import subprocess
import tomllib


ROOT = pathlib.Path(__file__).resolve().parents[1]


def main() -> None:
    config = ROOT / ".codex/config.toml"
    if config.is_file():
        project = tomllib.loads(config.read_text(encoding="utf-8"))
        owned_by_client = {
            "model", "model_reasoning_effort", "agents", "features", "sandbox_mode",
            "approval_policy", "approvals_reviewer", "network_access", "writable_roots",
            "sandbox_workspace_write",
        }
        assert owned_by_client.isdisjoint(project), "Project settings override native Codex preferences"

    for args in (
        ["node", "tools/codex-runtime/sync-skills.mjs", "--check"],
        ["node", "tests/test_codex_package_assets.mjs"],
        ["node", "tools/codex-runtime/validate-marketplace.mjs"],
        ["node", "tools/codex-runtime/test_validate_marketplace.mjs"],
    ):
        subprocess.run(args, cwd=ROOT, check=True, timeout=120)
    print("codex runtime structure: PASS")


if __name__ == "__main__":
    main()
