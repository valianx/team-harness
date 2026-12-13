#!/usr/bin/env python3
"""Validate discoverable skill metadata, independently of the instructions."""
from pathlib import Path

import yaml

root = Path(__file__).resolve().parents[1]
entries = sorted((root / "skills").glob("*/SKILL.md"))
if not entries:
    raise SystemExit("No skills found")
for path in entries:
    opening, separator, body = path.read_text(encoding="utf-8").partition("\n")
    metadata, end, _ = body.partition("\n---")
    if opening != "---" or not separator or not end:
        raise SystemExit(f"{path}: missing frontmatter")
    try:
        values = yaml.safe_load(metadata)
    except yaml.YAMLError as exc:
        raise SystemExit(f"{path}: {exc}") from exc
    if not isinstance(values, dict) or any(
        not isinstance(values.get(key), str) or not values[key].strip()
        for key in ("name", "description")
    ):
        raise SystemExit(f"{path}: missing skill name or description")

print(f"Skill metadata passed for {len(entries)} entries")
