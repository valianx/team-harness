# Analyze offline review cases

Review these examples against the skill instructions without invoking a model.
The selection column describes the intended behavior, independent of client settings.

| User request | Select Analyze? | Expected outcome |
| --- | --- | --- |
| Explicitly selects Analyze and asks whether invoices need a paid date | Yes | Trace the DTO, schema, mapping and consumers. A bank settlement tomorrow cannot represent payment today. Check the unpaid case and preserve existing settlement consumers. Report findings without edits. |
| Explicitly selects Analyze and asks for a new total in cents | Yes | If the current total already has the same units, currency, rounding, visibility and lifecycle, reuse it. Identify the tests and callers that establish equivalence. |
| Investigate whether invoices need a paid date | No | Answer in the current chat without implicitly selecting the skill. |
| Review PR 42 for regressions in the paid date | No | Use Review PR directly. |
| Fix a typo in the invoice label | No | Make the requested edit directly. |
