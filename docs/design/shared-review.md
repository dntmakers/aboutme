# Shared review

Status: Accepted (2026-12-25), ready to build. A signed-in person can read a
published resume and send its owner written feedback. The feedback is private
between the two of them.

| Document                                                            | Owns                                                           |
| ------------------------------------------------------------------- | -------------------------------------------------------------- |
| This page                                                           | Behavior, privacy, abuse, removal, attackers and decisions     |
| [Contract](shared-review-contract.md)                               | Tables, locks, routes, errors, export, sweep, files and tests  |
| [UI](ui/shared-review.md), [copy](ui/shared-review-copy.md)         | Public page link, review page, owner's panel, setting and copy |
| [Legal text](shared-review-legal.md)                                | Privacy Policy and Terms changes in both languages             |
| [ADR 0033](../adr/0033-shared-review.md)                            | The decision and the rejected alternatives                     |
| [ADR 0003](../adr/0003-public-namespace-and-no-operator-surface.md) | What one account may see of another                            |

The product name is “Góp ý” in Vietnamese and “Feedback” in English, because
“Review changes” already names the owner's check of an assistant's proposals.
One comment in it is “nhận xét” and “comment”, so deleting the whole is never
taken for removing one. Code, tables and routes say review.

## Rules

1. **Two readers.** Only the resume's owner and the person who wrote a review
   can read it, except that aboutme reads one its owner
   [reports](#reports-and-removal). Visitors and other reviewers see no review,
   name or count, and no public representation says whether one exists.
2. **The owner decides.** Reviews are open only on a live resume with sign in to
   view off, whose owner published it with the switch on.
3. **Text only.** A review holds comments in plain text. It holds no score,
   rating, ranking, reaction, link or file, and aboutme derives none.
4. **One way.** The owner resolves or deletes a review and cannot reply. aboutme
   is not a messaging service.
5. **People only.** No agent tool reads or writes a review, a block or the
   setting.
6. **Opening the review page records nothing.** A record exists only after a
   person saves a review.

## Who may review

Any signed-in account may review a resume while all of these hold:

- the resume is live, sign in to view is off, and its reviews are on;
- the account does not own the resume;
- the owner has not blocked the account; and
- the resume holds fewer than 50 reviews, or the account already has one there.

A [sign-in-to-view](viewer-analytics/sign-in-to-view.md) pass is not an account:
it names nobody and cannot write. A resume behind that gate takes no reviews, so
no route has to join a pass to an account, which would tell the owner who viewed
it.

The owner opening their own review page is told it is their resume. Every other
refusal, for a missing, private, gated, closed, full or blocking resume, is the
same `404 review_unavailable`. A blocked person who still sees the public link
can infer the block. That is accepted: hiding it would need the public page to
read the visitor's session, which
[ADR 0010](../adr/0010-public-artifact-revocation.md) and
[ADR 0022](../adr/0022-viewer-privacy-and-counting.md) keep out.

## What a review holds

An account has at most one review per resume and edits it in place.

| Part         | Rule                                                                                             |
| ------------ | ------------------------------------------------------------------------------------------------ |
| Name         | 1 to 80 characters, typed by the reviewer for this review; the form starts with the account name |
| Overall note | At most one, 1 to 2,000 characters                                                               |
| Comments     | At most 20, each 1 to 1,000 characters, each about one section or one entry                      |
| Whole review | At least one note or comment; at most 8 KiB of UTF-8 comment text                                |

**Text rules.** The server trims text, normalizes it to NFC, and turns CRLF into
LF. It refuses control characters other than LF, line and paragraph separators,
and every invisible character: format characters, which include the
bidirectional controls and tag characters, and the rest of Unicode's
default-ignorable set. Three stay allowed because emoji are built with them: the
zero width joiner U+200D and the variation selectors U+FE0E and U+FE0F.
Vietnamese needs none, and the zero width non-joiner U+200C is refused. Text
that shows nothing without those three counts as empty. After dropping them and
applying NFKC, text that holds `://` or `www.` in any letter case is refused. A
name also refuses LF. Text is stored as typed otherwise, shown only as a text
node, and never turned into a link. A bare domain such as `node.js` stays
allowed because technology names look like domains.

The review page cleans what a paste brings along, so the writer is not blamed
for characters they cannot see. A tab or a blank filler becomes a space, every
other line or paragraph separator becomes LF, and in the name a space, and the
refused invisible characters are dropped. Visible text never changes, and text
is not trimmed or normalized while it is written. The server's refusals stay the
rule, and they catch any client that skips this step.

**The name is a claim.** The owner sees it with the note that aboutme has not
verified it. The account name is not used directly: it can be a person's real
name from Google or LinkedIn, it cannot be edited, and it was not given for
display to others.

### Anchors

A comment points to a section, or to one entry of a section, by the stable keys
of the [resume document](data.md#resume-aggregate). It stores the section key,
the section type and the entry ID, never the resume's text. Personal details
have no anchor; the overall note covers them.

| Event                                       | Effect on the comment                                                                    |
| ------------------------------------------- | ---------------------------------------------------------------------------------------- |
| The reviewer adds or moves an anchor        | It must exist in the resume's current public projection, so a hidden entry is unknown    |
| The owner edits, reorders or moves an entry | The comment stays on it; the label follows the new title                                 |
| The owner hides an entry                    | The owner still sees its title; the reviewer sees the section type and “no longer shown” |
| The owner deletes the entry or section      | Both sides see the section type and “no longer on the resume”; the comment stays         |
| The reviewer edits another comment          | An anchor already in the stored review is kept even if the entry is gone                 |
| A checkpoint restore brings the entry back  | The comment is on it again, because restore keeps entry IDs                              |

The reviewer's page uses one phrase for hidden and deleted entries, so it never
tells which happened.

## What each side sees

| Person       | Sees                                                                                                                                                    | Never sees                                                                                    |
| ------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| Owner        | The typed name, text, anchors, first and last save times, whether a review is new or edited, and for 7 days that a review was removed and by which side | The reviewer's email, account name, avatar, account ID, resumes, or that they opened the page |
| Reviewer     | Their own review, which comments are resolved, and the resume address as it was when they last saved                                                    | Whether the owner read it, other reviews, any count, the owner's email or account ID          |
| Other people | The public link to the review page, while reviews are open                                                                                              | That any review exists                                                                        |
| Agents       | Nothing                                                                                                                                                 | Reviews, blocks, counts and the setting                                                       |

The reviewer's list links to the resume only while reviews are open to them and
its current address equals the one they last saved against. A rename therefore
never tells an old reviewer the new address.

## Actions

| Who      | Action               | Effect                                                                                                                                          |
| -------- | -------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------- |
| Reviewer | Save                 | Creates or replaces their review while reviews are open to them                                                                                 |
| Reviewer | Delete               | Removes the review for both sides, also after reviews close; leaves the owner a [removed row](#removed-reviews)                                 |
| Owner    | Resolve, reopen      | Marks one comment; the reviewer sees the mark. Changing a resolved comment's text or anchor reopens it                                          |
| Owner    | Delete               | Removes the review for both sides at once and leaves a [removed row](#removed-reviews); the reviewer may write again                            |
| Owner    | Block                | Removes every review that person wrote on any of the owner's resumes, and refuses new ones on all of them; works from a review or a removed row |
| Owner    | Unblock              | Lets the person write again; nothing comes back                                                                                                 |
| Owner    | Report               | Opens an email to aboutme ([removal](#reports-and-removal)); changes nothing                                                                    |
| Owner    | Turn the setting off | Refuses new reviews and edits at once; keeps the ones received                                                                                  |

There is no hide action. Only the owner and the writer can read a review, so
hiding would do what resolve or delete already does.

A block applies to an account, not a person: someone may register again with
another email address. The owner's complete stop is the setting.

### Removed reviews

A writer could post abuse and delete it before the owner acts. So a delete by
either side, and a block, leave a marker for 7 days. It holds the review's ID,
resume, writer, typed name, creation and removal times, and whether the writer
or the owner removed it. It holds no text, comment or anchor.

- **The owner can still block.** The Feedback panel lists removed reviews by
  typed name, time and who removed them, with one action: block this person.
  Rows of a blocked writer are hidden. The panel holds the newest 200, and one
  writer can have at most 50 markers, so one account cannot push its own out.
- **Deleting frees no allowance.** A marker counts toward its writer's 10 new
  reviews a day and 50 standing reviews. It does not count toward the
  resume's 50.
- **Nobody else sees it.** The writer meets it only in their own export, which
  is where their personal data belongs. No route shows it to them.
- **It proves nothing about the text.** It only says that a review existed.

It goes with the resume or either account. A review that expired leaves none.

## The setting

`feedbackEnabled` is a publication setting beside the showcase switch. It is
owner-only, set only in the publish dialog, and no agent tool reads or changes
it.

- **On by default.** The dialog shows the switch on when the owner publishes a
  resume that has no stored choice, and publishing stores the choice shown.
- **No silent opening.** The stored value starts empty, and an empty value means
  closed. A resume that is already live when this ships stays closed, and its
  switch shows off, until its owner turns it on. Those owners published under
  text that did not mention reviews.
- **Kept across changes.** Unpublishing, renaming and turning on sign in to view
  keep the stored choice. While sign in to view is on, the switch is disabled
  and reads as unavailable.

### Publishing and revocation

| Change                            | New reviews and edits | Received reviews, for the owner | The reviewer's copy                    |
| --------------------------------- | --------------------- | ------------------------------- | -------------------------------------- |
| Switch off                        | Refused               | Kept                            | Readable and deletable                 |
| Unpublish                         | Refused               | Kept                            | Readable and deletable, without a link |
| Sign in to view on                | Refused               | Kept                            | Readable and deletable, without a link |
| Rename                            | Open at the new slug  | Kept                            | Readable and deletable, without a link |
| Resume or owner's account deleted | Refused               | Deleted                         | Deleted                                |
| Reviewer's account deleted        | Refused               | Deleted                         | Deleted                                |

The setting is public state: the page bar and the public JSON carry it. Changing
it raises the resume revision, which is the
[public generation](../adr/0010-public-artifact-revocation.md), without a drain:
an old page still in flight shows only a link to a page that answers 404. A save
rechecks every condition on the locked resume row, so once a publish change
succeeds no later save commits. Turning reviews on or off needs no recent
reauthentication; publishing keeps its own rule.

A review write never touches the resume row's data. It changes no revision,
ETag, cached page, preview card, view count or live stream.

## How the owner learns of a review

The resume list shows “2 góp ý mới” or “2 new” on the resume's card, and the
editor's Feedback tool carries a dot. Both read a count of reviews saved since
the owner last opened them, on page load and at most once a minute when the tab
becomes visible. The owner's Feedback panel marks exactly the reviews it
displayed as seen.

No email is sent. A mail that any signed-in stranger can trigger would be a way
to harass an owner and to spend the mail budget, and feedback does not expire
within days. No live stream frame is sent either: feedback is not urgent, and
the [stream](realtime.md) carries only resume revisions.

## Time and copies

- A review is kept up to 180 days after its writer's last save. The daily sweep
  deletes it from 178 days, which leaves room for a missed run, and reads stop
  at 180. The expiry time both sides receive is the 178-day mark, the earliest
  moment it can go. Resolving does not extend it.
- A [marker](#removed-reviews) is used for 7 days after the removal, then
  deleted by the next daily sweep.
- Backups keep deleted reviews until they expire, about five weeks.
- A block is kept until the owner removes it or either account is deleted.
- The owner's [export](shared-review-contract.md#export) holds the reviews
  received, their markers and the blocks. The writer's export holds the reviews
  written and their markers.
- Deleting either account deletes the review, because each half is personal data
  of both people and neither can hold it without the other's agreement.

## Limits

[Budgets](budgets-features.md#shared-review) owns the numbers. In short: 30
saves an hour per account, 10 new reviews a day, 50 standing reviews written per
account, 50 per resume, and 200 blocks per owner. A full resume refuses new
reviews until the owner deletes some or they expire. A determined group of
accounts can fill it; the owner's answers are delete, block and the switch.

## Reports and removal

aboutme has no page, role or route that reads another account's reviews
([ADR 0003](../adr/0003-public-namespace-and-no-operator-surface.md)). Reports
arrive by email and actions run out of band.

| Request                                                     | What happens                                                                                                                                     |
| ----------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------ |
| The owner wants a review gone                               | The owner deletes it, and may block the writer. It takes effect at once and needs nobody at aboutme                                              |
| The writer wants it gone                                    | The writer deletes it, or deletes their account                                                                                                  |
| The writer cannot sign in                                   | Account recovery first. aboutme deletes nothing for a person who cannot prove the account                                                        |
| The owner reports a serious breach                          | The steps below; the only operator action is deleting the writer's account                                                                       |
| The owner reports a lesser breach, such as rudeness or spam | The reply names delete, block and the switch. No operator action                                                                                 |
| Someone else asks about text in a review                    | aboutme replies that it cannot confirm that a review exists, and acts only on a legal duty                                                       |
| An authority requires removal                               | The operator deletes the writer's account when the order covers the account; otherwise asks the owner to delete the review and records the reply |

**Handling a report.** The Report link opens an email to `danny@aboutme.vn` with
the subject `Report feedback: {review ID}` and asks the owner to describe the
problem, attach a screenshot, and keep the review until aboutme answers.

1. The operator reads the review with `account-delete show-review <review-id>`,
   an extension of the existing
   [account deletion command](vietnam-host-operations.md). It prints the
   writer's account ID, their slugs, the typed name and the text as quoted
   strings.
2. The stored text is the evidence. A screenshot or pasted text only helps the
   operator understand the report, since an owner could invent it. If the review
   no longer exists when the operator looks, nothing can be proved and nothing
   is deleted.
3. A serious breach is a threat, sexual harassment, publishing someone's private
   data, fraud, malware, or text the law forbids. The operator then runs
   `confirm-review <review-id> <user-id>`, which deletes the writer's account
   through the self-delete path, with every review it wrote and every resume it
   owns. A writer who edits or deletes the review after the operator read it
   does not escape: the marker still names the writer for 7 days.
4. The operator replies to the owner within 2 working days. The host audit keeps
   the review ID, account ID, slugs, action, outcome and time for 180 days, and
   no review text or name.

There is no command that deletes one review. The owner can already do that, and
a second takedown would be a tool to edit what two people hold between them.
[Showcase](showcase.md) made the same choice.

## Attackers

| Attacker                                 | What they try                                                                                                                                           | What stops or bounds it                                                                                                                                                                                                                                                                                                                    | What remains                                                                                                                                                                                                                                                                                                                                                         |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anonymous visitor                        | Read reviews or counts; learn that a resume has any; write                                                                                              | Every review route needs a session before any lookup. The public HTML and JSON carry only whether reviews are open, identical for all viewers                                                                                                                                                                                              | They learn that the owner accepts feedback                                                                                                                                                                                                                                                                                                                           |
| Signed-in user, as reviewer              | Spam, harass, or fill the inbox; impersonate; phish with links; probe hidden entries, private resumes or account IDs; write after a block or switch-off | Per-account and per-resume limits; a delete that [frees no allowance](#removed-reviews) and leaves the writer blockable; refused links and invisible characters; a name marked as unverified; anchors checked against the public projection only; one 404 for every refusal; the check under the resume lock; delete, block and the switch | Bounded rude text until the owner acts; new accounts evade a block; a bare domain can be typed. A writer's edit or delete removes the text, so a report made afterwards cannot be proved from stored data. Two accounts that have no review there can learn that a resume holds 50, because the page says reviews are open while the review page answers unavailable |
| Signed-in user, as owner                 | Learn who a reviewer is; read reviews on other people's resumes; forge a report to get someone deleted                                                  | The owner's responses hold no email, account name, avatar or account ID. Every query is scoped by the session's account. The operator judges only stored text                                                                                                                                                                              | The owner can copy the text and publish it elsewhere                                                                                                                                                                                                                                                                                                                 |
| Hostile resume content                   | Reach a reviewer inside the signed-in app: script, links, a fake form                                                                                   | The review page uses the sanitized public projection and the one renderer, with the app's CSP. Entry labels in the form are text nodes cut at 60 characters. The composer sits outside the sheet                                                                                                                                           | A resume can say anything in words, as on its public page                                                                                                                                                                                                                                                                                                            |
| Hostile review text                      | Script or markup in the owner's editor; prompt injection into the owner's assistant; terminal control codes to the operator; a broken layout            | Text nodes only, no HTML and no linkifier; no agent tool returns a review; the command prints JSON-quoted text; control and bidirectional characters refused; the body wraps and clips inside its card                                                                                                                                     | A person who pastes a review into their assistant passes it on themselves                                                                                                                                                                                                                                                                                            |
| Stolen session                           | Read received and written reviews; write in the victim's name; block or delete                                                                          | CSRF on every write, the same limits, and logout everywhere. Reviews written are listed for the victim to delete                                                                                                                                                                                                                           | Deleted reviews are not recoverable; no recent reauthentication guards them, as for resume edits                                                                                                                                                                                                                                                                     |
| Stolen MCP token                         | Read reviews or open the setting                                                                                                                        | Cookie-only routes, no tool, and the setting absent from agent responses                                                                                                                                                                                                                                                                   | None through this feature                                                                                                                                                                                                                                                                                                                                            |
| Network position                         | Read or change a review in transit                                                                                                                      | The existing TLS edge and HSTS; `no-store` on every review response; the review page's address holds only a public slug                                                                                                                                                                                                                    | That a client opened `aboutme.vn`                                                                                                                                                                                                                                                                                                                                    |
| Compromised web container on the host    | Collect reviews from server rendering                                                                                                                   | The browser reads reviews from Go directly. The web container never requests a review route and holds no session                                                                                                                                                                                                                           | It serves the app's script, so it could change what a browser runs, as for resumes today                                                                                                                                                                                                                                                                             |
| Compromised server container             | Everything the application role can read                                                                                                                | Nothing new; it already holds the resumes                                                                                                                                                                                                                                                                                                  | Review text and the writer-to-owner link, up to 180 days                                                                                                                                                                                                                                                                                                             |
| Database writer without application keys | Read, forge, move or delete reviews and blocks; open the setting                                                                                        | Constraints keep shapes and cross-account rules valid. No key or credential is stored, so a review row grants no access                                                                                                                                                                                                                    | A forged review could mislead an owner or an operator; the operator checks times and account state                                                                                                                                                                                                                                                                   |
| Leaked backup                            | Link reviewers to owners and read the text                                                                                                              | Encrypted backups in Vietnam, five weeks, 180-day retention, and no email or account name copied into these tables                                                                                                                                                                                                                         | The user table in the same backup resolves the account IDs                                                                                                                                                                                                                                                                                                           |

## Decided choices

The roadmap leaves these open. Each is decided here with its reason.

| Choice                             | Decision                                                | Reason                                                                                                                                                  |
| ---------------------------------- | ------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Who reads a review                 | The owner and its writer                                | A public review ranks people by its tone, invites defamation, and needs the moderation surface ADR 0003 rules out                                       |
| Where reviews are written          | An app page reached by a plain link on the public page  | The public page stays identical for everyone and never reads the session                                                                                |
| Reviewer's name                    | Typed per review, marked unverified                     | Account names were not given for display and cannot be edited                                                                                           |
| Owner's replies                    | None                                                    | A conversation needs notifications, blocking and moderation on both sides; the owner acts on the resume instead                                         |
| Resumes live before this ships     | Closed until the owner turns reviews on                 | The policy promises an email before a change in what is collected; nothing changes for anyone who does not act                                          |
| New review notice                  | A count in the app, no email                            | See [above](#how-the-owner-learns-of-a-review)                                                                                                          |
| Reviews on a resume behind sign-in | Not offered                                             | See [who may review](#who-may-review)                                                                                                                   |
| Storage time                       | Up to 180 days from the last save                       | Long enough for a job search; the same period the product uses for tombstones and audits                                                                |
| Takedown                           | The owner's delete, or deletion of the writer's account | The showcase precedent, with no new operator power over stored text                                                                                     |
| After a delete                     | A marker without text for 7 days                        | Without it, posting and deleting would escape the block and the daily limit. Keeping the text as evidence would hold what both people were told is gone |

## Legal

aboutme is the controller of review data, as for all account content. It
processes a review to perform its agreement with the writer, who asks to send
it, and with the owner, who opens the resume to feedback. The
[legal text](shared-review-legal.md) states it.

**Needs verification.** Decree 147/2024/NĐ-CP defines a social network as an
information system that lets its users provide, exchange, interact and share
information with each other
([Luật sư Việt Nam](https://lsvn.vn/nhung-thuat-ngu-ve-mang-xa-hoi-tai-nghi-dinh-147-2024-nd-cp-a150547.html),
a secondary source). Private feedback between two people, with no public post,
feed or profile, is far from that decree's subject, but the wording is broad.
This design claims no legal conclusion. Check the official text before the
public announcement, with the other open items in [operations](operations.md).

**Open, for the owner of aboutme.** This design does not decide either.

1. Whether Decree 147/2024/NĐ-CP applies, as above.
2. What the operator does when an authority orders one review removed, the order
   does not cover the writer's account, and the resume's owner does not answer.
   ADR 0033 item 7 rules out a command for it. The data model allows
   `DELETE FROM resume_reviews WHERE id = …`; comments cascade and no other
   state needs repair.

## Release

One release, one migration, additive. No server flag: the setting starts closed
on every live resume. A rollback to the earlier version leaves the tables unused
and the column ignored; reviews already written stay until the newer version
returns or an account is deleted, whose cascades still remove them. The earlier
version has no sweep for them, which matters only 178 days after release.

The change to the public page's bar, the Go HTML validator and the web image
ship together, as for the [project entry points](project-entry-points.md).
