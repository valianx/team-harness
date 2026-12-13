# Publish a review

Preview the event, body and every inline comment with its changed line and
side. Include the reviewed commit. Put cross-file issues in the body. Avoid
repeating findings already covered by existing threads. Use COMMENT for
incomplete required coverage. Explain any account restriction, including
self-review, without switching accounts or substituting an event.

An explicit choice of the displayed review authorizes that payload.
`--auto-publish` authorizes the recommended review without a menu.
Reuse applicable authorization. A request to review alone never posts.

Before writing, refresh the repository, PR, head, base and relevant comments.
If code moved, compare the affected delta and update findings. Check the new
merge base when the base changed. Keep the reviewed SHA explicit. If coverage
is historical, describe the uncovered changes. Ask only for missing authority
when the destination, event or content changes beyond the request.

Submit one GitHub review with `commit_id` set to the reviewed SHA, `event`
(APPROVE, REQUEST_CHANGES or COMMENT), `body` and `comments` containing path,
line, side and body. Use the provider or POST to `repos/OWNER/REPO/pulls/NUMBER/reviews`.
If an anchor is rejected, retain the finding in the body with its original
location. For a requested reply or body edit, target the selected thread or
review instead. After a timeout, check the author's remote review and inline
comments before retrying. Report the outcome and retain unsent text.
