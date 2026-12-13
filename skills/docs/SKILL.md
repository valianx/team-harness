---
name: docs
description: Generate Obsidian documentation for a service, database, API, library or product.
---

# Documentation

Identify the topics, language (`--lang`, defaults to English), and folder
(`--folder`, defaults to a slug of the topic). Use `--vault <name>` to select
an explicit configured vault. Resolve its path through the active host.
Otherwise use the bound [workspace](../workspace/SKILL.md). For a remote
workspace, use the explicit documentation target or a declared local
deliverable directory.

Inspect original sources for each topic. Use the [vault guide](../../references/documenter.md)
when structuring Obsidian pages. Apply
[write-documents](../write-documents/SKILL.md) to write only the pages and
diagrams that help readers use the documented system. Group related topics
and cite files or authoritative references for factual claims. Delegate
independent research or review questions when helpful.

Check the delivered pages and assets against their sources. Verify links and
the output location. Return the document or vault path and any material
limits to its coverage.
