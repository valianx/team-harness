---
name: translate
description: Discover, extract, and translate frontend strings for i18n.
---

# Translate

Follow the [localization guide](../../references/translator.md) in this chat.
Use the requested scope, source language and target locale. With no path,
inspect the current project. Detect its source language and default the target
to neutral English. Preserve the source strings as the source locale.

- **Full translation** discovers strings, builds a product glossary, sets up
  missing i18n support, translates and replaces hardcoded UI text.
- **`glossary` or `glossary-only`** writes the product glossary without changing
  application code.
- **`apply` or `translate-only`** uses the existing glossary and i18n integration
  to translate new strings.

Honor the project's existing locale conventions. Verify locale keys,
placeholders, plural forms and the affected screens. Keep the glossary in
`docs/glossary.md` and the translation report in the bound workspace, where
file-mode reports use `00-translation.md`.
