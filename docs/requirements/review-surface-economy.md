# Review scope and generated files

The shared [review method](../../references/_shared/inline-review-contract.md)
uses a committed range. In the Team Harness checkout, only a successful
distribution check and byte equality with a canonical source at the reviewed
head justify skipping a repeated body. Generated adapters, changed sources
and unproven copies remain in scope. Other repositories retain all paths.

Report each proven path, canonical source, checker and total excluded lines.
Compute line totals from the full rename-aware comparison before filtering.
A moved file contributes only its edits. Binary files have unknown text
coverage and contribute no text lines. Review path changes independently.

If a checker fails or is unavailable, disclose the limitation and omit no
files. When a checker covers every changed body, identify the checked copies
and verify distribution effects. A successful comparison alone makes no claim
about correctness or readiness to merge.
