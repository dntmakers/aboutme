# 0033: Private feedback on another person's resume

Status: Accepted (2026-12-25). The [design](../design/shared-review.md) owns the
details and the reasons behind smaller choices.

## Context

The roadmap asks that signed-in people can read and review another person's
resume when its owner allows it, on by default for a resume with open access.

Accepted decisions bound it. Users have no public page or identifier, and the
app has no operator surface (ADR 0003). Public pages are the same for every
viewer and public routes do not read the session (ADR 0010, ADR 0022). ADR 0022
also requires a new decision for any feature that records a viewer. Agents
cannot publish and must not receive untrusted instructions (ADR 0018). The
product never scores or ranks people.

## Decision

1. **Private between two people.** A review is readable only by the resume's
   owner and its writer. No public page, count or listing shows that one exists.
2. **Plain text on anchors.** A review is an optional overall note and up to 20
   comments, each tied to a section or entry by its ID. It holds no score,
   rating, link or file, and there are no replies.
3. **A typed name.** The writer types the name the owner sees, and the owner is
   told it is not verified. The owner never receives the writer's email, account
   name, avatar or account ID.
4. **The owner's setting.** `feedbackEnabled` is a publication setting, shown on
   when an owner publishes a resume with no stored choice. An empty stored value
   means closed, so resumes already live stay closed until their owner acts. It
   works only while the resume is live with sign in to view off.
5. **A plain link, not a public form.** The public page links to an app page. It
   reads no session and stays identical for all viewers.
6. **Recording a person who chooses to act.** This is the new decision ADR 0022
   asks for. A record exists only when a signed-in person saves a review.
   Opening the resume or the review page records nothing, and the owner is not
   told.
7. **Owner tools, no operator surface.** The owner resolves, deletes, blocks and
   reports. Reports arrive by email. For a serious breach the operator deletes
   the writer's account with the out-of-band `account-delete` command, located
   by review ID. No command deletes or edits a single review.
8. **Bounded life.** A review is kept up to 180 days after its last save, and
   goes with the resume or either account. A delete by either side removes the
   text at once and leaves a marker without text for 7 days, so the owner can
   still block the writer and the writer's limits still hold. Only the owner
   sees the marker in the app. Both people's exports include what is stored.
9. **No agent access.** No agent tool reads or writes a review, a block or the
   setting.
10. **No email.** The app shows a count of new reviews.

## Alternatives rejected

- **Public comments under the resume.** Needs moderation, ranks people by tone,
  and breaks the identical public page.
- **Showing the account name.** It may be a real name from a provider, was not
  given for display, and cannot be edited.
- **Anonymous reviews.** The owner could not weigh the feedback, and abuse would
  carry no name at all.
- **A share link per reviewer.** The owner would need to send links first, which
  is not on by default for open access.
- **Replies.** Turns feedback into messaging, with its own abuse and notices.
- **Email for each review.** Any signed-in stranger could trigger mail to an
  owner.
- **Opening every live resume at release.** Collects data about owners who
  published under different text.
- **A single-review takedown command.** Gives the operator power to edit what
  two people hold, for a need the owner's delete already meets.

## Consequences

- One person's action now stores data tied to another account's resume. Every
  query is scoped to one of the two accounts.
- Account deletion locks reviews and blocks in ID order, since one review
  belongs to two accounts.
- A blocked person can infer the block, and can register again.
- Owners of resumes published earlier must turn reviews on themselves.
- A change to public reviews, replies or agent access needs a new decision.

## History

- 2026-12-25: first recorded.
- 2026-12-25: added the 7-day marker to item 8 before release. A writer could
  post abuse, delete it, and so avoid the block and the daily limit. Keeping the
  text of an edited or deleted review as evidence was rejected.
- 2026-12-25: renamed the setting to `feedbackEnabled` and the public field to
  `feedbackOpen` before release, because `reviewsEnabled` sat one letter from
  the assistant review setting `reviewEnabled`. The
  [contract](../design/shared-review-contract.md) states the names.
