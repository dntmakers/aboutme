# 0032: Private tracks

Status: Accepted (2026-12-25). Decided under the owner's instruction of
2026-12-25 that roadmap v1.x designs choose and record their own decisions. The
[tracks design](../design/tracks.md) and the
[tracks contract](../design/tracks-contract.md) apply it. Nothing is implemented
yet.

## Context

The roadmap adds tracks: a private record of what a person learns and does over
time, like a diary, that can feed projects, evidence and the resume
([roadmap](../plans/roadmap.md#v1x-a-place-to-build-a-career)). It asks for a
decision on whether tracks are ever public.

Four accepted decisions bound the design. Public URLs belong to a resume, and a
person has no public page (ADR 0003). The project library is the one private
aggregate beside the resume, and it reaches a public page only through a resume
that links it (ADR 0029). An assistant acts through scopes the owner granted,
and a grant for one kind of data does not reach another (ADR 0018, ADR 0029). An
assistant's write to a published resume waits for the owner's review (ADR 0031).

## Decision

1. **Private, and never public in this version.** A track entry belongs to one
   account. No public route, share link, public projection, showcase field or
   discovery file reads it. Making tracks public later needs a new decision.
2. **A small plain entry.** An entry holds a date, a title, plain text, a kind
   from a closed list, technologies, `https` links and an optional library
   project of the same account. It holds no rich text, file or image.
3. **Feeding is an owner action over existing writes.** An entry reaches the
   project library only when the owner starts a project from it or adds it to a
   project in the web interface. Both run the ordinary project write, so text
   that a live resume may show has one way in. Nothing copies from an entry to a
   resume, and nothing runs in the background.
4. **Links are text.** The server stores a link and never requests it. Tracks
   add no evidence: only GitHub evidence confirms an item (ADR 0030).
5. **New scopes.** An assistant reads tracks with `tracks:read` and writes them
   with `tracks:write`. A grant made before these scopes exist does not hold
   them. Setting an entry's project also needs `projects:read`.
6. **Assistant writes save at once and are marked.** Tracks are never public, so
   a write needs no review. Each entry records whether an assistant or the owner
   wrote it last, and the page shows it.
7. **Account data.** Tracks are bounded per account, included in the export,
   deleted at once on request, and deleted with the account.

## Alternatives rejected

- **Public tracks or a shareable entry.** Adds a public object outside a resume
  and its publish, revocation and privacy rules (ADR 0003, ADR 0010).
- **Tracks inside the resume document.** A diary is not resume content, and the
  document is bounded, versioned and rendered as one aggregate (ADR 0004).
- **Entries as fields of a library project.** A project is optional for an
  entry, and most entries have none.
- **Rich text.** Needs the sanitizer and a renderer for text no one else reads.
- **A server operation that turns an entry into a project.** A second write path
  into project text, with its own review and revocation rules to keep in step.
- **Automatic suggestions of projects or resume bullets.** aboutme hosts no
  model; the owner's assistant can read tracks when granted.
- **Tracks tools under the project or resume scopes.** A token granted for
  resumes or projects would silently read a diary.
- **Proposals for assistant writes to tracks.** Review protects what a viewer
  sees; no viewer sees tracks.
- **Fetching links for titles or previews.** An outbound request to an address
  the user chose, for a private note.
- **A bin for deleted entries.** Keeps text the owner asked to remove.

## Consequences

- One table, `track_entries`, and migration 00027. The same migration lets the
  database store the two scopes, so ADR 0018's scope set grows to six.
- The scopes ship in two releases, as project scopes did: the first accepts a
  grant that holds them, the second offers them and raises the schema floor.
- The account export gains `tracks` and its version rises by one. Backups hold
  entries, and deleted entries, for up to 30 days.
- An assistant granted `tracks:read` reads every entry and sends what it reads
  to its provider. The consent page, the MCP guide and the Privacy Policy say
  so.
- An assistant holding `tracks:write` and `projects:write` can move text from an
  entry into a project with two tool calls. The project call follows the project
  rules, including the change review rules of ADR 0031.
- Entries are plain text in the database, as resumes and projects are. A
  database reader or a leaked backup reads them.
- The Privacy Policy gains a paragraph in both languages.

## History

- 2026-12-25: decided as a new record for roadmap v1.x, with the tracks design
  and contract.
