# Proposal sources

Status: designed 2026-12-25 and implemented. It is the evidence rule of
[assistant review](assistant-review.md) and adds to
[assistant proposals](change-review.md#proposals-and-parts).

A proposal that adds an achievement, a number or a fact names the source the
owner gave. One without a source is accepted by the tool and marked for the
owner. The server finds the added claims; the assistant only names sources.

A mark means "no source was named", never "false". A source is what the
assistant says the owner gave it. The server cannot check it, and the screen
says so.

## The `source` input

`upsert_entry`, `update_personal_details` and `update_project` gain one optional
input, the only tools whose proposals carry text the assistant wrote:

```json
{ "source": { "kind": "owner_document", "note": "2025 annual report" } }
```

| `kind`            | Meaning                                      | `note`   |
| ----------------- | -------------------------------------------- | -------- |
| `owner_statement` | The owner said it in the conversation        | Refused  |
| `owner_document`  | A document the owner gave the assistant      | Required |
| `resume`          | Another resume of this account, by its title | Required |
| `library_project` | A library project of this account, by name   | Required |

One source covers one call. Claims from two sources take two calls.
`link_project` and `refresh_project_entry` take no input: their text comes from
the library, so the server records `library_project` with the project's name,
cut to the note limits, or no source when nothing is left of the name.

### Keeping job post text out

There is no kind for a job post, because a post says what an employer wants and
proves nothing about the owner. The note is a name, not a quotation. After NFC
and trimming, the server refuses with `validation_failed` a note that:

- is shorter than 2 or longer than 80 code points, or has more than 12 words;
- has a line break, tab, other control character, or a format character (Unicode
  `Cf`: direction overrides and isolates, zero-width characters, soft hyphen,
  byte order mark, tags), which would hide or reorder the shown name;
- contains `://`, `www.` or `@`;
- comes with an unknown kind or any other member.

An unknown kind or member and a wrong type are refused by the input schema; the
rest by `resumeclaim.ParseSource`. The refusal never repeats the note.

A refused note saves nothing, so the assistant sends the call again. These rules
leave no room for a post or a paragraph of one. The server cannot recognize a
phrase of a post in a short note or in resume text; the guide forbids it and the
[client proof](assistant-client-proofs.md) checks for it.

### Where a source goes

| Call result | What happens to `source`                                             |
| ----------- | -------------------------------------------------------------------- |
| `proposed`  | Stored with the claims the call added                                |
| `saved`     | Checked by the same rules, then dropped; nothing is stored or marked |

A direct save has no review screen on which a mark could help. The source is
part of the request digest when present, so the same idempotency key with
another source is refused like any other changed request.

## What counts as a claim

A claim is one added line, field or entry. The server finds it by comparing a
part's `result` with the known text. It uses no model and no word list of
achievements, so the same input always gives the same marks.

### Known text

| Changed text                    | Known text                                                                            |
| ------------------------------- | ------------------------------------------------------------------------------------- |
| A field of an entry             | Every field of the same entry in the stored resume                                    |
| The headline or a profile entry | The whole stored resume except contact details, because a summary restates the resume |
| A library project               | The whole stored project, in every language                                           |

"Stored" means the resume or project row, never the assistant's own view, so a
claim cannot become known by being proposed first.

### Rules

| Reason        | Applies to                                                             | A claim when                                                         |
| ------------- | ---------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `achievement` | Each line of rich text, the headline, and a project's summary, outcome | Fewer than half of its distinct words occur in any single known line |
| `number`      | The same lines                                                         | It has a number that no known text has                               |
| `fact`        | Each fact field below                                                  | Its normalized value is not empty and differs from the stored field  |

Fact fields: job title, employer, degree, school, certificate title and issuer,
project and custom title and subtitle, skill and language name, every date and
level, and a project's name, role and technologies.

- **Lines** are the plain text lines of
  [`resumetext`](assistant-review.md#comparison-tool): one per paragraph, line
  break or list item.
- **An added entry** gives one `fact` claim for all its fact fields together,
  and one claim per line of its text. An added skill is therefore a claim.
- **Technologies** give one claim listing the added items.
- One line that meets two rules is one claim with two reasons.
- Never a claim: a deletion, a reorder, hiding or showing an entry, a section
  name, layout, styling, a photo crop, a link address, a city or country, a
  contact detail, the resume title and its language.

The half rule lets an assistant reword or split a bullet without a mark, and
marks a bullet that is mostly new. A full rewrite and a translation are marked
too; an assistant names the `resume` source for a translation.

### Normalization

Text is NFKC, lower case, with white space collapsed. Vietnamese marks stay, so
`ban` and `bán` differ. A word is a run of letters, marks and digits holding at
least one letter.

Before numbers are read, nonspacing marks (`Mn`) and format characters (`Cf`)
are removed, so an invisible character neither hides nor splits a number, and a
decimal digit of any script (`Nd`) is read by its value. The Arabic percent,
decimal and thousands signs read as `%`, `.` and `,`.

A digit run that no letter comes right before is a number: `300ms`, `3x` and
`10GB` hold 300, 3 and 10. A run that follows a letter, as in `K8s`, `HTML5` or
`USD2M`, is a number unless its whole word, with any suffix or `%` after it,
occurs in the known text. It is compared as that word and never by value.

1. Read `.` and `,` between digits as separators. When every group after the
   first has exactly three digits, and the first has one to three and is not
   `0`, all separators group thousands. Otherwise the last one is the decimal
   mark and the others group thousands.
2. Multiply by a following suffix, after at most one space: `k`, `nghìn`,
   `ngàn`, `thousand` by 10³; `m`, `tr`, `triệu`, `million` by 10⁶; `b`, `bn`,
   `tỷ`, `tỉ`, `billion` by 10⁹. The suffix is a whole word, so `300ms` stays
   300, and a one-letter suffix must touch the number.
3. A following `%`, `phần trăm` or `percent` makes it a percentage, a different
   number from the plain value.
4. Compare exact values, never floating point.

Known gaps, accepted: a number written in words is not a number, though a new
line is still a claim; `1.234` reads as 1,234; a year or version counts as a
number; a small untrue change to a known line with no number is not marked; a
product name new to the known text is marked as a number.

### Examples

Known text is `Built the payment API in Go for 10,000 users.` unless stated.

| Proposed line                                             | Claim                              |
| --------------------------------------------------------- | ---------------------------------- |
| `Built a payment API in Go for 10.000 users`              | None                               |
| `Built the payment API in Go for 10k users`               | None                               |
| `Built the payment API in Go, cutting latency by 40%`     | `number` (`40%`)                   |
| `Led a team that moved billing to Kubernetes`             | `achievement`                      |
| `Mentored 3 interns across two offices`                   | `achievement`, `number` (`3`)      |
| Job title `Backend Engineer` to `Senior Backend Engineer` | `fact`                             |
| A new skill entry `Terraform`                             | `fact`                             |
| Summary with `10,000 users`, known in a job               | None for the number                |
| `Xây API thanh toán bằng Go cho 10.000 người dùng`        | `achievement`; the number is known |

## Attaching a source

After a call merges its parts into the proposal, in the same transaction, the
server detects the claims of every part the call touched. A claim's identity is
its part, its field and its normalized line.

- A claim that existed before the call keeps its source, or its lack of one.
- A new claim takes the call's source. With no source it is unsourced.
- A claim whose line left the proposal is removed with its source.

To answer a mark, the assistant repeats the call with the same content and a
source. When a call leaves the assistant's view unchanged and names a source,
that source goes to the unsourced claims of the parts the tool writes: the
entry, the personal details, or the project. A call that also adds content
sources only what it adds, so a later source never covers an older claim
silently.

A change whose claims or sources changed gets a new sequence number, so the
owner never accepts a change that differs from the one on screen.

## Storage

Migration `00025` adds one nullable column, `claims jsonb`, to the table that
holds resume proposals and to the table that holds library project proposals; if
both kinds share a table, once. It creates no table and no index. The existing
table grants to `aboutme_app` cover it.

```json
{
  "sequence": "12",
  "claims": [
    {
      "part": "entry:work:018f5b6a-9a3e-7c21-8b1e-000000000002:description",
      "field": "description",
      "key": "9f86d081884c7d659a2feaa0c55ad015",
      "line": "Built the payment API in Go, cutting latency by 40%",
      "reasons": ["number"],
      "numbers": ["40%"],
      "source": { "kind": "owner_document", "note": "2025 annual report" }
    }
  ]
}
```

- `part` is the part key of the proposal. `field` is the field inside the part:
  `description`, `jobTitle`, `text.vi.outcome`, or `entry` for the joined facts
  of an added entry. `key` is the first 16 bytes of the SHA-256 of `field`, a
  zero byte and the normalized line, in hex.
- `line` is display text: the line, or fact values joined by `·`, cut to 200
  code points with `…`. A date is `YYYY-MM`. `numbers` is as written.
- `source` is `null` for an unsourced claim.
- `sequence` is the highest change sequence number the claims were computed for.
  When it differs from the proposal's, or the column is `NULL`, the reader
  detects the claims again and keeps each source whose part and key still match.
  This covers proposals older than the column and parts written by a release
  without it. A read never writes.

Constraints: the value is `NULL` or a JSON object, and its text is at most
1,048,576 bytes. Its bytes, counted as the parts are, join the part bytes under
the existing limits of 1 MiB per proposal and 4 MiB per account; passing either
answers `proposal_limit`.

The migration sets `lock_timeout` to 5 seconds in Up and Down, like the earlier
ones. Down drops the column. It only adds, so it raises no schema floor.

## What it adds to the proposal contract

The proposal contract owns proposals, parts, changes and their routes. This
design attaches at five points:

1. **Tool call.** `resumeapi.AgentCall` and `projectapi.AgentCall` gain
   `Source *resumeclaim.Source`, part of the request digest when present.
2. **Merge.** After the parts are merged and before the proposal row is written,
   `resumeclaim.UpdateResume` or `UpdateProject` returns the new claims and
   marks the changes it touched. It runs under the proposal's row lock.
3. **Clearing.** Every statement that removes part values, on accept, reject,
   expiry, withdrawal or a dropped part, removes the matching claims. A decided
   proposal has `claims` `NULL`.
4. **Reads.** Each pending change gains `claims`, in part order then line order,
   in the owner's REST read and in `list_proposals`. An item is `field`, `line`,
   `reasons`, `numbers` and `source`; REST names stay as shown and the MCP
   result uses the same names. `key` and `part` are not returned.
5. **Write result.** A `proposed` result gains `unsourced_claims`, the same
   items for the changes this call touched, so the assistant can ask the owner
   at once.

Accept never requires a source and never changes text because of one. Accepting
stores nothing about claims in the resume.

## Export and retention

Claims live and die with the part values: at most 14 days pending, deleted when
the change is decided, expired or withdrawn, and with the resume or account. The
7-day outcome record holds none. Backups hold them as they hold proposals.

The account export's pending proposals gain `claims` on each resume change and
each project proposal, in the stored form without `key`. This is export version
5; version 6 adds [tracks](tracks-contract.md#export). Claims leave the size cap
unchanged, because they count inside the 4 MiB of proposals.

The privacy notice adds one sentence where it describes pending proposals, and
its date changes:

- vi: Mỗi đề xuất đang chờ còn giữ nguồn mà trợ lý nêu cho nội dung mới, gồm
  loại nguồn và một tên ngắn; dữ liệu này bị xóa cùng nội dung đề xuất.
- en: Each pending proposal also keeps the source the assistant named for new
  content, as a kind and a short name; it is deleted with the proposed text.

## On the review screen

`apps/web/app/components/editor/ProposalClaims.vue` renders inside each change
of the Proposed changes panel, below the current and proposed values and above
the actions. It takes the change's `claims` and shows nothing when there are
none. Copy is in `apps/web/app/i18n/proposal-claims.ts`.

```text
 Nội dung mới từ trợ lý AI
 [ Chưa có nguồn ]  40%
 Built the payment API in Go, cutting latency by 40%
 ----------------------------------------------------
 Terraform
 Nguồn trợ lý nêu: tài liệu bạn đưa, “2025 annual report”
```

| Element           | Value                                                                                                                                                                 |
| ----------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Block             | 16 px above, a 1 px `--hairline` top rule, 12 px padding above the heading; full width at every breakpoint                                                            |
| Heading           | `h5` inside a resume card, `h4` inside a project card, one level under the card's title; 14/1.5, weight 600, `--foreground`                                           |
| Check line        | `check` under the heading when any claim has no source, 14/1.5, `--muted-foreground`                                                                                  |
| List              | `ul`; unsourced claims first, then stored order; items separated by 12 px; five shown, the rest behind a `link` button                                                |
| No source chip    | Pill, 1 px `--input` border, no fill and no icon, 12/1.5 weight 600, `--foreground`, 2 px by 8 px padding                                                             |
| Numbers           | After the chip, 12/1.5, weight 600, tabular digits, 8 px gap, wrapping; joined by a comma and a space                                                                 |
| Line              | 14/1.5, weight 500, wraps with `overflow-wrap: anywhere`; plain text only, never HTML                                                                                 |
| Source line       | 14/1.5, `--muted-foreground`                                                                                                                                          |
| Assistant's count | `count(n)` in the assistant's second line, after the expiry, when any of its pending changes has an unsourced claim ([assistants](ui/proposed-changes.md#assistants)) |

The chip uses a border and words, with no color of its own, because a state is a
mark and never a color ([tokens](ui/typography-and-tokens.md#rules)). It carries
no icon: a question mark in a pill reads as a help button. It names the
assistant, so the owner does not take it for a missing link on the resume. It is
not a warning: Accept, Reject and Accept all work the same with or without it.
The Accept button of a change with unsourced claims gains `aria-describedby`
naming the block's heading. A stale change still shows its claims.

| Key                      | Vietnamese                                                  | English                                                          |
| ------------------------ | ----------------------------------------------------------- | ---------------------------------------------------------------- |
| `heading`                | Nội dung mới từ trợ lý AI                                   | New content from the AI assistant                                |
| `unsourced`              | Trợ lý chưa nêu nguồn                                       | No source named                                                  |
| `check`                  | Hãy kiểm tra xem có đúng với bạn không trước khi chấp nhận. | Check that it is true for you before you accept.                 |
| `count(n)`               | {n} thay đổi chưa nêu nguồn                                 | {n} changes with no source named (1: `1 change`)                 |
| `source.owner_statement` | Nguồn trợ lý nêu: bạn nói trong cuộc trò chuyện             | Source named by the assistant: you said it in the chat           |
| `source.owner_document`  | Nguồn trợ lý nêu: tài liệu bạn đưa, “{note}”                | Source named by the assistant: a document you gave, “{note}”     |
| `source.resume`          | Nguồn trợ lý nêu: CV khác của bạn, “{note}”                 | Source named by the assistant: another resume of yours, “{note}” |
| `source.library_project` | Nguồn trợ lý nêu: dự án “{note}” trong thư viện             | Source named by the assistant: library project “{note}”          |
| `more(n)`                | Xem thêm {n} mục                                            | Show {n} more                                                    |

A note renders in its own `bdi`, so a name written right to left cannot reorder
the words around it. The screen cuts a line past 200 characters and a note past
80 with “…”, the limits the server already holds, so a wider answer cannot fill
the card.

After `more`, focus moves to the first newly shown item. The library project
review uses the same component.

## Security

- A stolen token can name a false source. The screen always says the assistant
  named it, and the owner still decides.
- Source notes and claim lines are user content: shown as text, never logged,
  never in telemetry, and never on a public page, preview or cache.
- Detection reads only text already bounded by the document limits. A known text
  counts its first 2,000 lines. A new line walks at most 64 line matches for
  each of its distinct words; past that it counts as unknown. Both limits only
  add marks. A rich text field holds at most 16,384 code points and a proposal 1
  MiB, so one call walks at most about 34 million matches.

## Files

| Path                                                                                        | Content                                                  |
| ------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| `apps/server/internal/resumeclaim/source.go`                                                | `Source`, `ParseSource`, the note rules                  |
| `apps/server/internal/resumeclaim/number.go`, `text.go`                                     | Number reading and comparison, normalization, known text |
| `apps/server/internal/resumeclaim/claim.go`                                                 | A claim, its identity and the stored form                |
| `apps/server/internal/resumeclaim/detect.go`, `detect_project.go`                           | The three rules for resume parts and library projects    |
| `apps/server/internal/resumeclaim/update.go`                                                | Carrying and attaching sources                           |
| `apps/server/migrations/00025_proposal_sources.sql`                                         | The column and its constraints                           |
| `apps/server/internal/mcpapi/tool_sources.go`                                               | The `source` input and its schema                        |
| `apps/web/app/components/editor/ProposalClaims.vue`, `apps/web/app/i18n/proposal-claims.ts` | The review block and copy                                |

## Tests

- A table test holds every example above, each suffix and separator form in both
  languages, and the known gaps, so a change to one is deliberate.
- Property: detecting a part against its own `result` gives no claim, and the
  order of known lines changes nothing.
- Note rules: each refusal, at the limit and one past it; no response, log line
  or row holds a refused note.
- Merge: a claim keeps its source through a later call, a rebase and an
  unrelated accept; repeating a call with a source sources it; a call that adds
  content does not source an older claim.
- A proposal with `claims` `NULL`, or with an old `sequence`, reads with the
  right marks and writes nothing.
- Accept, reject, expiry, withdrawal, resume deletion and account deletion leave
  no claim bytes. The export holds claims without `key`.
- For all three tools with a direct save: a valid source saves and leaves no
  stored trace; an invalid one answers `validation_failed` and saves nothing.
- Migration Up, Down, Up, with the grants and lock timeout checks.
- Web: unsourced first, five then more, both languages, long unbroken text at
  320 px, note rendered as text when it holds markup.

## Decisions

1. **The server marks, the assistant only names.** An assistant that forgets, or
   a stolen token, cannot remove a mark by staying silent.
2. **A closed kind and a short name.** A free text source would be a place for
   job post text; a kind alone would not name the source.
3. **Lines and numbers, not a model.** aboutme hosts none, and an owner can see
   why a line was marked.
4. **Claims on the proposal row.** They share its lock, limits, deletion and
   export. A separate table would need its own of each.
5. **No refusal for a missing source.** The roadmap accepts the proposal and
   marks it; a refusal would teach assistants to invent sources.
6. **No `source` while `CHANGE_REVIEW_ENABLED` is off.** The three input schemas
   do not have it, and the guide text leaves out its source rule, so tool bytes
   stay as before and no guide asks for a refused field.
7. **Numbers compare as decimal strings.** Multipliers are powers of ten, so
   moving the decimal mark is exact, and a long run of digits costs linear time,
   which `math/big` parsing would not.
8. **A claim's source moves only with its part.** A part whose proposed value
   did not change keeps its stored claims, so a change that joins an older part
   never sources its text. A claim that moves to another part counts as new.
9. **Detection is linear in the new text.** 64 matches a word covers any entry
   of 64 lines or fewer. It runs while the account is locked, so a repeated-word
   text must not cost 2,000 steps a word.
10. **Export format 5.** Sources ship after the release that wrote format 4; a
    skipped number would be harmless.
11. **A trigger, not a check, clears claims on a closed row.** A check would
    make the release before this one fail to close a proposal that holds claims,
    and the migration would then raise the
    [schema floor](release-floors.md#schema-floor).
