# Regression probes

For a suspected regression, name the affected user and expected behavior.
Run the same focused assertion against the relevant base and reviewed head
under comparable conditions. Use disposable checkouts when necessary.
Keep project scripts away from credentials and use host isolation for untrusted
code. A temporary directory alone provides no execution isolation.

Report the two revisions, command, assertion, outcome and relevant differences.
A passing base and failing head support a regression only when the change causes
an unintended effect. A failure on both revisions may predate the change.
Setup failures, incomparable environments and missing evidence are inconclusive.
Continue the review and state which behavior remains untested.
