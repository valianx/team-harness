---
name: verify
description: Verify a committed local change and collect independent evidence when requested.
---

# Verify

Use the [shared review method](../../references/_shared/inline-review-contract.md)
to inspect the requested committed range in this chat. Use `review-pr` for a
remote PR. A verification request leaves the code and publication state alone.

Read the original objective and applicable acceptance criteria. Reuse the
current workspace, existing checks and any requested review focus. For
uncommitted changes, identify the local delta separately and state which
checks covered it. Never discard edits to prepare a review.

Follow the changed behavior through affected callers. Check the tests prove
the intended outcome, including failure handling. For a suspected regression,
use the [comparison guide](../review-pr/references/regression-probes.md).
Select the [security guide](../../references/security.md) for sensitive changes.
Use a separate native read-only opinion only when independence is needed.

Report confirmed defects, evidence, uncertainty and limits against the reviewed
commit. Distinguish checked generated copies from reviewed behavior. When a fix
advances the head, verify the changed decisions and record the corrected
revision separately. Continue [author review](../spec/references/author-review.md)
when this check belongs to an existing delivery.
