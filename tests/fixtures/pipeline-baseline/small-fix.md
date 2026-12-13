# Baseline fixture — small-fix

**Class:** small fix. One defect on one readable path, no public surface, no
security control.

## Request text

```text
The authoring-budget suite prints its advisory count before its own PASS line,
so a run with zero advisories reads as if a signal were suppressed. Print the
count after the signals and say "no advisory signals" when there are none.
```

## Expected touched surface

| Path | Kind |
|---|---|
| `tests/test_authoring_budgets.py` | production |

No `agents/**`, no `skills/**`, no installer, no hook, no outward surface.

## Acceptance criteria

- Cover both zero and nonzero advisory counts.
- Check the focused suite without changing enforcement thresholds.
