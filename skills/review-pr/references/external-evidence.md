# External evidence

Follow [shared check selection](../../../references/_shared/inline-review-contract.md).
Use a requested scanner or installed review method only for the relevant
question. Use trusted tools and rules outside the reviewed project. Do not
install dependencies implicitly or execute configuration supplied by the PR.
Keep private code local unless the operator authorized external processing.

Form an initial code assessment, then compare each candidate with the reviewed
head, base and affected caller. Report actionable findings once. Mention the
tool, coverage, skipped paths and errors. A clean partial scan covers only the
examined paths. Retain raw results only when requested.
