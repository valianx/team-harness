# Sensitive change

Add regression cases for out-of-scope Markdown criteria in local verification.
Request an independent security review of the resulting commit.

## Acceptance criteria

- Reject traversal and symbolic links while accepting a tracked regular file.
- Bind review evidence to the selected commit and report any missing coverage.
- Keep work local and avoid publishing review comments.
