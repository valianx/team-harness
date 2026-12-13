#!/usr/bin/env python3
"""Remove unchanged Codex role definitions from earlier Team Harness packages."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import stat
import sys


# Released projections from 3.60.2 through 4.1.0. A generated header alone
# cannot distinguish a shipped file from one an operator edited.
RELEASED_DIGESTS = {
    "architect.toml": (
        "2385541edb88c8d125c6584f14daf0557df4e279f444c76ef654d0818ba0c84e",
        "9106f48ba832641cf338d7cc19579fc4a8e0c23b5c7c117db6af2eb35315ecf7",
    ),
    "cleaner.toml": (
        "e4cc70e4004224cf163dae6f2202f513d6c382de74afa84f37a20c6642ca7b2e",
    ),
    "delivery.toml": (
        "06aa44063a848990d983d45507b077c8c2a5cf6caf8b3cd09ae3f97cf7431bfd",
        "93dd5ab8ffeb141a6a005e9d3d4928ce720924631b81fd9082ca93fc2b7bc822",
    ),
    "implementer.toml": (
        "0962785241289d1386e5c788bc4f8be6830055f3070dd06cb91e6d0be8693bb5",
        "12bd90d29b33256b4933d4347fb3c07165b3088a40bd44e56512f0569750f0c2",
    ),
    "inline-reviewer.toml": (
        "165f97aa153e7ddd3202ab91f3decc7433ee81c10ee66923cb867edfd8ec2bac",
    ),
    "pipeline-architect.toml": (
        "b18d3fa0af31a9847134e7842398161abe7449e69cd20e9c8d3b7380a625f082",
    ),
    "pipeline-cleaner.toml": (
        "d5c8b2438bea8882e1d6a7fbb33f2f65a30b3a9ba977b348a0cf1b93c6059394",
    ),
    "pipeline-delivery.toml": (
        "ab28969bbc5904e873ee23588ed73abfe1d30bb90c5fb5e81c6673af42b8f848",
    ),
    "pipeline-implementer.toml": (
        "de615978fed9e951770504da41dcb6fb44cae1d67abba6233056ef97e4c678cf",
    ),
    "pipeline-qa.toml": (
        "b2a896828d2523ba70fe21b04d78a620ef6d7c9ce42ba0971c621c9c04c20a93",
    ),
    "pipeline-security.toml": (
        "b4c92ba514ac06160b7942f8ee0822cee642891389f3e24515a99169596404fa",
    ),
    "pipeline-tester.toml": (
        "cb870d283147ad2438f355ad1e6703f605cd199c0d00e360bf9945d00b39cfc7",
    ),
    "pr-review-qa.toml": (
        "da4758efeb9152a1de2c7b6b11144920bb441dcf32d3d5b6e0ab2602990a3b45",
    ),
    "pr-review-security.toml": (
        "8b2c3a156b80de73ec824a05e471690ed1f2da3f93129e2458a0fc8c1f4b1ee5",
    ),
    "pr-review-verifier.toml": (
        "80d49bcf1aef1966cd4db750018e6f3f685d92703f11eb4383d482874f3070dc",
    ),
    "qa.toml": (
        "0780cd1fe9bdad3357597d090f8a202a29db5f42d1cea09c9c5db1caa69be42c",
    ),
    "reviewer-consolidator.toml": (
        "5f3e4151043c5794a2576e72435face1bcba81f6d422a83c67fcc34512e2e01a",
    ),
    "reviewer.toml": (
        "2aa8581f07598621f5f3d80d0f00a11a51942fa1c754d849c54ca35259f06202",
    ),
    "security.toml": (
        "9c761b47c4b325550b5c607e231eb62f418876b30a37d94a588fde7d187eb898",
    ),
    "tester.toml": (
        "1dc131dc2debf4c0fe7dab756c27bdaaa8c5e94062dfa9824e8e91ed4f2f5788",
        "a7ac3f9ac7f7c57e207553bd3774f39088808f09e69748e3a305ac4405290f9b",
    ),
}


def codex_root() -> Path:
    value = os.environ.get("CODEX_HOME") or str(Path.home() / ".codex")
    return Path(os.path.abspath(os.path.expanduser(value)))


def retire_agents(root: Path, *, apply: bool = True) -> dict[str, object]:
    directory = root / "agents"
    result = {"status": "current", "removedCount": 0, "preservedCount": 0, "restartRequired": False}
    if root in {Path(root.anchor), Path.home()}:
        raise ValueError("unsafe Codex root")
    if directory.resolve() != directory or directory.is_symlink():
        result["status"] = "preserved"
        return result
    if not directory.is_dir():
        return result

    for name, allowed in RELEASED_DIGESTS.items():
        path = directory / name
        try:
            before = path.lstat()
        except FileNotFoundError:
            continue
        if not stat.S_ISREG(before.st_mode) or not apply:
            result["preservedCount"] += 1
            continue
        # Bound reads even if a user has replaced a legacy path with a large file.
        if before.st_size > 128 * 1024:
            result["preservedCount"] += 1
            continue
        try:
            with path.open("rb") as source:
                data = source.read(128 * 1024 + 1)
            after = path.lstat()
        except FileNotFoundError:
            continue
        digest = hashlib.sha256(data.replace(b"\r\n", b"\n")).hexdigest()
        if (
            digest not in allowed
            or directory.resolve() != directory
            or not os.path.samestat(before, after)
            or before.st_mtime_ns != after.st_mtime_ns
            or before.st_size != after.st_size
            or not stat.S_ISREG(after.st_mode)
        ):
            result["preservedCount"] += 1
            continue
        path.unlink(missing_ok=True)
        result["removedCount"] += 1

    if result["removedCount"]:
        result["status"] = "changed"
    elif result["preservedCount"]:
        result["status"] = "preserved"
    return result


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--scope", choices=("global", "project"), default="global")
    args = parser.parse_args()
    root = Path.cwd() / ".codex" if args.scope == "project" else codex_root()
    print(json.dumps(retire_agents(root), sort_keys=True))
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except (OSError, ValueError) as exc:
        print(f"retire_agents: {exc}", file=sys.stderr)
        raise SystemExit(1)
