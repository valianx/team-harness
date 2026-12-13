# Choosing a specialist

The native general agent owns the objective, implementation, evidence and
requested delivery. A clear fix can go straight to `implement`. Use `spec`
when the next session would benefit from written decisions and acceptance checks.

| Need | Use | Return |
| --- | --- | --- |
| Design trade-off | Architecture guidance or one architect | Decision, constraints and alternatives |
| Independent work | One owner per disjoint change | Changed files, checks and remaining risks |
| Independent local review | `verify` with selected reviewers | Findings anchored to the committed candidate |
| Existing PR review | `review-pr` | Same-chat findings checked against the captured PR revision |

Send a focused question and point to the relevant input. Keep logs outside
the conversation. Reuse existing evidence and ask for another review only
when a correction, changed input or unanswered question warrants it.
Client-specific role availability is documented in the [installation guide](install.md).
