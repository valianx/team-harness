# Validation and corrections

## Purpose

Complete applicable validation with current evidence and focused corrections.

## Requirements

### Requirement: Reviewers report related findings together

A selected reviewer SHALL investigate the assigned scope and group related
instances by root cause when the evidence supports it. Each return SHALL name
scope covered, untouched scope and limits. Main SHALL preserve the original
finding and record its disposition with the reviewed candidate.

#### Scenario: A common defect appears in multiple locations
- **WHEN** a reviewer finds several in-scope instances with a common cause
- **THEN** the finding links the affected sites and describes their shared cause

### Requirement: Findings and repairs retain their evidence

Main SHALL reuse applicable review and execution results while their relevant
inputs are unchanged. When a concrete finding is addressed, Main SHALL retain
the original outcome, identify the corrected candidate and verify the affected
behavior. An unavailable or failed check remains visible in delivery evidence.

#### Scenario: Two reviewers report the same defect
- **WHEN** independently returned findings identify the same cause in the same scope
- **THEN** Main groups the evidence for disposition and preserves both original returns

#### Scenario: A correction affects a test input
- **WHEN** the repair changes a tested dependency, scenario or environment
- **THEN** Main runs the affected checks against the corrected candidate and reuses unrelated evidence

### Requirement: Further work requires a concrete unresolved question

Main SHALL assess actual findings under the authorized scope. After a failed
check or corrective attempt, Main SHALL diagnose the cause and identify new
evidence or a different corrective action before retrying. An unresolved
blocking finding remains explicit. An accepted concern is carried forward
with its rationale and any needed PR disclosure.

#### Scenario: A reviewer repeats an accepted finding without new evidence
- **WHEN** a later observation repeats the same issue with the same applicable evidence
- **THEN** Main preserves the existing disposition and avoids reopening the same correction

#### Scenario: A risk calls for independent advice
- **WHEN** the operator requests a review or a material question benefits from independent judgment
- **THEN** Main assigns the fresh scope and existing evidence through `verify` without repeating already covered checks
