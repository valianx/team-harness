# Measuring Team Harness changes

Choose a measurement that exercises the behavior being changed. Keep comparable
revisions, requests, runtime/model/effort settings and explicit limits; report
quality and resource use together. Fixtures and tooling are maintained here;
execution results belong in an external or ignored workspace.

| Question | Reusable entry | Scope |
| --- | --- | --- |
| Which behaviors must a simplification preserve? | [Behavior baseline](behavior-baseline.md) | Current and historical paths, review identity, model tables and client boundaries. |
| Does plan-review guidance detect and repair defects? | [Plan-review A/B runner](../../tools/benchmarks/plan_review/README.md) | Fresh textual plan reviews with synthetic defect/control cases, blind adjudication, native tokens and wall time. |
| How does direct work compare with planned work? | [Cases and protocol](pipeline-baseline.md) | Measure quality, latency and resources with identical tasks and budgets. |
| What evidence exists for adaptive PR reviews? | [Historical PR-review evidence](native-pr-review.md) | Recorded implementation and pilot limits; broader comparative quality/cost measurement remains open under #662. |

For a live comparison, declare cases, repetitions, order, budgets and the same
quality criteria before observing results. Keep positive and negative controls.
Use native usage when available, count cached input and reasoning within their
reported totals once, and preserve unknown consumption and failed trials.
Different runtimes/models require separate comparisons; mixed totals describe
the workload. Small samples, prompt-context labels and provenance checks do not
establish whole-workflow improvement, statistical significance or billed savings.
