---
name: gcp-costs
description: Analyze Google Cloud costs and optimization opportunities using read-only evidence.
---

# Google Cloud costs

Use the [cost analysis guide](../../references/gcp-cost-analyzer.md) in this chat.
Inspect all accessible projects when no scope or `all` is given. Accept project
IDs and `--service <name>` to narrow the scope. Use `--quick` for idle resources.

Use authenticated `gcloud` and read-only Cloud Asset, Billing, Recommender,
Compute and optional BigQuery billing data where available. Confirm the
accounts and project scope. State unavailable data and distinguish measured
costs from savings estimates. Keep resource changes outside the cost analysis.

Retain the report in the selected [workspace](../workspace/SKILL.md) or explicit
deliverable target. Use `00-gcp-costs.md` in file modes.
