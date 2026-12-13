# pr-review-drift-tolerance Specification

## Purpose
Preserve completed PR-review work when the remote PR changes, reconcile affected findings without mandatory restarts, and retain the operator's publication choice with an accurate reviewed scope.

## Requirements

### Requirement: The security classifier informs the current review

The classifier SHALL separate advisory risk signals from an explicit security
selection. Sensitive path, filename and content matches, unmatched executable
suffixes and tier-4 classification can recommend additional checks.
`security_selected` and its compatibility field `security_required` SHALL
remain true only for an explicit request. Main SHALL report selected defensive
security checks and their coverage in the same review.

Configuration suffixes `.json`, `.yaml`, `.yml`, `.toml`, `.ini`, `.cfg` and
`.properties` classify as non-executable by default. Sensitive path, filename
or content checks take precedence. Manifest names such as `package.json` and
`go.mod` remain sensitive by filename. Indeterminate classification supplies
no affirmative selection.

#### Scenario: A configuration-only PR has no sensitive matches
- **WHEN** the changed configuration has no sensitive path, name or content match and there is no explicit request
- **THEN** Main reports the classifier's scope and performs applicable technical checks directly

#### Scenario: A configuration change contains a sensitive token
- **WHEN** the content scan reports a known-sensitive match
- **THEN** Main considers the recommended security check in the current review

#### Scenario: The operator explicitly requests a security check
- **WHEN** the request selects the security focus
- **THEN** Main includes the selected check regardless of suffix classification

### Requirement: PR updates preserve captured review work
Changes to the PR head, base, commit list, code, conversation or mergeability SHALL NOT discard captured evidence, reports, findings or drafts or require a full review restart. The coordinator SHALL retain the original reviewed identity, record the latest observation separately and reconcile only affected claims. Existing assessments SHALL remain reusable for their captured snapshot without implying coverage of unreviewed code. A corrupt identity or different repository/PR SHALL remain distinguishable from ordinary movement and SHALL NOT replace valid retained evidence.

#### Scenario: A version commit arrives during review
- **WHEN** a new commit changes only release metadata while findings remain applicable
- **THEN** Main continues with the existing review and retains its draft

#### Scenario: A change affects a finding
- **WHEN** later code or discussion changes a finding's relevance
- **THEN** the coordinator adjusts that finding with evidence while retaining the original assessment and unrelated completed work

#### Scenario: Refresh fails or returns a different target
- **WHEN** a new observation cannot be captured or validated for the same PR
- **THEN** the original review artifacts remain intact and the limitation is reported without replacing them with unrelated or invalid evidence

### Requirement: Publication preserves completed review work
The normal publication path SHALL present the complete review and ask which action to take. Selecting Approve, Request changes or Comment only by its displayed number or an unambiguous action phrase SHALL authorize publication of that review with the selected event, even when it differs from the recommendation. Main SHALL align the verdict line to that choice and proceed without another confirmation when findings, comments and destination are unchanged. Defer and Cancel SHALL NOT authorize publication. Native publication restrictions SHALL remain in force without silently substituting another event or identity.

Remote PR movement alone SHALL NOT revoke approval of unchanged, accurately scoped review content. The flow SHALL offer publication of the retained review with its reviewed commit and coverage limits, using COMMENT when current applicability or new code coverage is unknown. Changes to the review's substantive content, destination or event outside the operator's choice SHALL be presented for approval unless already explicitly authorized. Failed or uncertain publication SHALL preserve the run for recovery, and an uncertain write SHALL be checked for prior success before retrying.

#### Scenario: The PR keeps moving
- **WHEN** additional commits arrive before publication
- **THEN** the coordinator retains the completed review and its publish choice without requiring a stationary PR or a full restart

#### Scenario: An inline anchor is no longer publishable
- **WHEN** a retained finding cannot be posted at its original inline location
- **THEN** its claim and historical location are preserved in the review body and the revised review is offered for approval

#### Scenario: Publication fails
- **WHEN** GitHub rejects a write or its outcome is uncertain
- **THEN** drafts, reports and the captured snapshot remain available for resume and no duplicate write is attempted without checking the prior outcome

#### Scenario: The operator selects any publication event
- **WHEN** the complete review has been previewed and the operator selects Approve, Request changes or Comment only by number or an unambiguous action phrase
- **THEN** Main treats that selection as confirmation, aligns only the verdict line if needed and proceeds to publication with the selected event without asking again

#### Scenario: The operator defers or cancels
- **WHEN** the operator selects Defer or Cancel
- **THEN** Main performs that selected action and does not publish

#### Scenario: The review changes beyond the selected event
- **WHEN** new or changed findings, comment content or a different destination are not covered by the operator's existing authorization
- **THEN** Main shows the complete revised review and asks only for the missing authorization

#### Scenario: The selected event is unavailable
- **WHEN** GitHub does not permit the selected event for the active identity
- **THEN** Main preserves the review and reports the concrete restriction without asking to confirm the same event again, changing accounts or publishing another event without authorization
