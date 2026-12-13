# Test selection and execution

Select checks for observable behavior and follow the project's test conventions.
Identify the question, candidate revision, scope, acceptance criteria and
available evidence from the current task. Reuse evidence when its inputs still
apply. Inspect supporting context only when needed to answer the question.

In authoring mode, edit only assigned test or evidence paths, never product
source, acceptance or coordinator state. In review mode, remain read-only. Use
the smallest warranted tests and run only assigned relevant commands with
existing local tools. Main coordinates Git unless the assignment explicitly
grants nonoverlapping Git ownership. Keep default tests hermetic; do not install
tooling or use real credentials. For database or frontend behavior, read the
assigned data model or wireframe when relevant. Change test infrastructure or
coverage configuration only when explicitly assigned.

For assigned regression work, the test should fail at the selected base for
the documented defect and pass on the updated candidate when that run is
assigned. Do not fabricate a red result. For an approved pre-implementation
contract, author only the assigned test scaffold and use the supplied helper.
Distinguish target failures from syntax, fixture, infrastructure and unrelated
failures; never silently skip missing infrastructure. Never remove, skip or
weaken tests merely to get a pass.

Return test decisions, changed tests or inspected scope, exact assigned
commands and results, evidence, omissions, findings and limits in concise
prose or the requested format. Keep private data out of artifacts; no fixed
report layout is required.
