# Tracks

Tracks are a private record of what a person learns and does over time: dated
entries, like a diary, that can later feed the project library. Only the account
that wrote an entry can read it. [ADR 0032](../adr/0032-private-tracks.md)
records the decisions, the [tracks contract](tracks-contract.md) owns the table,
the API and the agent tools, and the [page design](ui/tracks.md) owns the screen
and its copy.

Status: decided on 2026-12-25 under the owner's instruction that roadmap v1.x
designs choose and record their own decisions. The server side of the first
release is built; the pages and the second release are not.

## Decisions

| ID  | Decision                                                                                       | Reason                                                                                        |
| --- | ---------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| T1  | Tracks are never public in this version: no public route, share link, projection or listing    | A diary holds unfinished and personal text; public URLs belong to a resume (ADR 0003)         |
| T2  | An entry is plain text with a closed kind, technologies, links and an optional library project | No sanitizer path, safe to render, and easy for a person or an assistant to write             |
| T3  | An entry reaches a project only by an owner action that runs an ordinary project write         | No second write path into text a live resume may show; the owner sees what is copied          |
| T4  | Nothing copies from an entry to a resume; the path is entry to project to resume               | The resume keeps one way in, with its own review and publish rules                            |
| T5  | Agents need new scopes, `tracks:read` and `tracks:write`                                       | A token granted for resumes must not read a diary (the ADR 0029 reason, stronger here)        |
| T6  | An agent write saves at once and is marked as written by an assistant                          | Nothing here is public, so review (ADR 0031) has nothing to protect; the mark keeps it honest |
| T7  | A deleted entry is gone at once; there is no bin and no history                                | The smallest rule; the export is the owner's copy                                             |
| T8  | Links are stored and shown, never fetched, previewed or checked                                | No outbound request, so no new request-forgery surface; evidence stays with GitHub evidence   |
| T9  | The interface names the feature "Nhật ký" in Vietnamese and "Tracks" in English                | "Nhật ký" is the natural word; English keeps the name scopes and tools use                    |

## Entry

| Field          | Rule                                                                                              |
| -------------- | ------------------------------------------------------------------------------------------------- |
| `date`         | A calendar date, `YYYY-MM-DD`, from 1970-01-01 to tomorrow, as below                              |
| `kind`         | One of `learning`, `work`, `project`, `achievement`, `note`                                       |
| `title`        | Plain text, 1 to 120 characters after trimming, on one line                                       |
| `body`         | Plain text, at most 8,192 UTF-8 bytes; line breaks are kept; may be empty                         |
| `technologies` | At most 10, each 1 to 40 characters after trimming, unique ignoring case                          |
| `links`        | At most 5 of `{ url, label }`; `url` is absolute `https`, at most 1,024 bytes; `label` at most 80 |
| `projectId`    | Null, or a library project of the same account                                                    |

The server adds `id`, `revision`, `createdBy`, `updatedBy`, `createdAt` and
`updatedAt`. `createdBy` and `updatedBy` are `owner` for a signed-in session and
`agent` for an assistant token; no request sets them. A session of the
[mobile app](mobile-auth.md) is the owner's.

- **Date.** A person may choose up to tomorrow by the clock of their own device.
  The server does not know that clock, so it accepts any date up to the latest
  local tomorrow on earth: the UTC time plus 14 hours, plus one day. An entry
  dated later than the device's tomorrow, which another time zone or an
  assistant can write, keeps its date when it is edited.
- **Kinds.** `learning` is a course, a book or a concept; `work` is something
  done in a job; `project` is progress on a side, school or open source project;
  `achievement` is an award, a certificate, a promotion or a talk; `note` is
  anything else. The list is closed, and a kind is a label for filtering, never
  a claim the service checks.
- **Text.** The server normalizes line endings to LF and rejects any other
  control character except a tab. Nothing is parsed as Markdown or HTML, and the
  page renders the text as text with its line breaks.
- **Technologies.** A name fits the project technology limit of 40 characters,
  so one written as its project writes it (`PostgreSQL`) moves to a project
  unchanged.
- **Links.** The scheme is stored lowercase and the rest as given. A link is
  what the owner typed: the server never requests it.
- **Project.** Every write checks under the owner lock that `projectId` names a
  project of the same account. Deleting that project clears the field and keeps
  the entry.

## Limits

[Budgets](budgets-features.md#knowledge-and-tracks) holds the numbers: 1,000
entries and 4 MiB of entry text per account. An entry's size is the UTF-8 length
of its title, body, technologies, and link addresses and labels, stored with the
row, so the account total is one sum under the owner lock. A write that would
pass either limit answers `track_limit` and stores nothing.

## List and filter

The list is newest date first, then newest entry first, 50 a page, with an
opaque cursor. Six filters combine:

| Filter       | Matches                                                      |
| ------------ | ------------------------------------------------------------ |
| `kind`       | Entries of that kind                                         |
| `technology` | Entries that name it, ignoring case                          |
| `projectId`  | Entries linked to that project                               |
| `from`, `to` | Entries dated on or after, and on or before, that date       |
| `q`          | Entries whose title or body contains the text, ignoring case |

`q` is a literal substring of 1 to 80 characters: no wildcard, no word stemming,
and accents matter. Every list response also carries the account's entry count
and its distinct technology names, so the page draws its count line and its
technology filter without a second request. The page keeps the filters in its
address (`/app/tracks?kind=learning&technology=Go`).

## Feeding projects

An entry feeds the library only when the owner acts in the web interface. Both
actions are sequences of writes that already exist; the server adds no
operation, and nothing runs in the background.

**Start a project from an entry.**

1. The dialog shows a project the owner can edit before anything is saved: the
   name from the entry title, the entry's technologies, the entry text as the
   description, and two optional choices, Repository link and Demo link, each
   offering the entry's links and defaulting to none.
2. `POST /api/v1/projects` creates the project in the interface language.
3. `PUT /api/v1/tracks/{id}` sets the entry's `projectId`.
4. The project editor opens.

**Add an entry to an existing project.** The owner picks a project and, apart
from the link itself, two optional additions: the entry's technologies the
project lacks, and the entry text appended to the description of one chosen
language of the project.

1. With either addition chosen, `PUT /api/v1/projects/{id}` saves the merged
   project under its revision, as any project edit does.
2. `PUT /api/v1/tracks/{id}` sets the entry's `projectId`.

Rules for both:

- **Text to description.** The browser escapes every character of the entry
  text, makes a `p` of each run between blank lines and a `br` of each single
  line break, and sends the result as the description. Both tags are in the rich
  text allowlist, and Go sanitizes the description as it does every project
  write ([projects](projects.md)).
- **Limits.** A merge that would pass a project limit (20 technologies, 16 KiB
  of description, 30 projects) is refused in the dialog before any request.
- **Public effect.** A project a published resume shows is public text
  ([projects contract](projects-contract.md#generations-and-revocation)). When
  an addition would change such a project, the dialog says how many public
  resumes show it and that the change appears at once.
- **Partial failure.** The project write comes first. If the entry write then
  fails, the project is saved and the entry is not linked; the page says so and
  offers the link again. Nothing is rolled back, because both states are valid.
- **No resume change.** Neither action links a project to a resume. Showing a
  project on a resume stays in the project screens and the resume editor.
- **Unlinking** is an entry edit that clears the project. It changes no project.

The project editor lists the entries linked to its project, newest first, with a
link to the filtered Tracks page.

Tracks add no evidence. A link in an entry is not checked against any account,
and a project's "confirmed" items come only from
[GitHub evidence](github-evidence.md).

## Agents

A connected assistant reads tracks with `tracks:read` and writes them with
`tracks:write`. A grant made before these scopes exist holds neither, and each
tracks tool answers `scope_denied` until the owner approves them on the consent
page. A write that sets or changes `projectId` also needs `projects:read`. The
[contract](tracks-contract.md#agents) lists the five tools.

- An assistant's write saves at once. The entry carries `updatedBy: agent`, and
  the page marks it.
- An assistant has no tool that starts a project from an entry. It may call
  `create_project` and `update_track_entry` itself when it holds
  `projects:write` and `tracks:write`; each call follows that tool's own rules,
  including the [change review](change-review.md) rules for a project that a
  resume under review links.
- No tool publishes, and no tracks tool reads or changes a resume.
- The consent page states that an assistant granted `tracks:read` reads every
  entry and sends what it reads to its own provider.

## Export and deletion

- The account export gains `tracks`, every entry in list order with all its
  fields, from export version 6 on.
- Deleting an entry removes its row in the request's transaction. Backups keep
  it until they expire, up to about 5 weeks.
- Account deletion removes every entry by cascade, through both the self-delete
  path and the operator `account-delete` command.
- Deleting a library project clears `projectId` on its entries in the same
  transaction, by the foreign key. The entries' revisions do not change; a later
  save that still names the deleted project answers `project_not_found`, and the
  page clears the field.

## Privacy

The Privacy Policy gains one paragraph in each language, and its date changes
with the release. Vietnamese:

> **Nhật ký.** Các mục nhật ký bạn viết (ngày, tiêu đề, nội dung, loại, công
> nghệ, liên kết và dự án bạn gắn) được lưu trong tài khoản của bạn và chỉ bạn
> xem được. Nhật ký không có trang công khai. Trợ lý AI bạn kết nối không đọc và
> không ghi được nhật ký. Mục bạn xóa bị xóa ngay khỏi tài khoản; bản sao lưu cơ
> sở dữ liệu giữ bản cũ trong tối đa khoảng 5 tuần sau đó. Nhật ký có trong tệp
> xuất dữ liệu và bị xóa cùng tài khoản.

English:

> **Tracks.** The entries you write (date, title, text, kind, technologies,
> links, and any project you attach) are stored in your account, and only you
> can read them. Tracks have no public page. An AI assistant you connect cannot
> read or write tracks. An entry you delete is removed from your account at
> once; database backups keep earlier copies for up to about 5 weeks after that.
> Tracks are in your data export and are deleted with your account.

No assistant can hold a tracks scope in the first release, so the text says so.
The release that offers the scopes replaces that sentence in both languages,
before the consent page offers them, with:

- VI: "Trợ lý AI bạn kết nối chỉ đọc hoặc ghi nhật ký khi bạn cấp quyền đó; nội
  dung trợ lý đọc sẽ được gửi tới nhà cung cấp của trợ lý."
- EN: "An AI assistant you connect reads or writes tracks only when you grant
  that permission; what it reads goes to the assistant's provider."

Nothing about tracks is counted, and no entry text enters a log, a metric label
or an error message.

## Security

Tracks hold no key and no secret, so there is no key custody and no recovery
step. Authorization is the session with ownership, or an assistant token with
its scopes and ownership. Revocation is session or grant revocation, reread
inside each write transaction. Every failure refuses.

| Attacker                                 | Trace                                                                                                                                                                                                                                 |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anonymous visitor                        | No public route reads the table. `/api/v1/tracks` without a session is `401`. No public page, JSON, Markdown, sitemap, `llms.txt`, card or showcase field holds an entry                                                              |
| Signed-in user against another account   | Every query filters by the caller's user id. Another account's entry and a missing one both answer `track_entry_not_found`; another account's project answers `project_not_found`. Cookie writes need the CSRF token and exact Origin |
| Hostile content                          | Text renders as text. A link is `https`, shown with `rel="noopener noreferrer nofollow"`, and never requested by the server. Text copied into a project is escaped by the browser and sanitized by Go                                 |
| Stolen session                           | Reads and writes tracks, as it does the rest of the account, until the session is revoked or expires                                                                                                                                  |
| Stolen MCP token                         | Reaches tracks only when its grant holds a tracks scope. Revoking the grant ends it; each write rereads the grant in its transaction                                                                                                  |
| Network position                         | HTTPS only; responses are `no-store, no-transform`                                                                                                                                                                                    |
| Compromised container on the host        | The Go and database containers hold entries in plain text. Nuxt never receives them: the page fetches in the browser, and no server render reads tracks                                                                               |
| Database writer without application keys | Can read and change entries; nothing is signed. Cannot publish them, because no public read selects the table                                                                                                                         |
| Leaked backup                            | Holds every entry, and entries deleted in about the last 5 weeks, in plain text                                                                                                                                                       |

## Release order

1. **Tracks for people.** Migration 00027, the API, the page, the export field,
   the privacy text and the five tools. The migration lets the database store
   the two scopes, and token checks, token refresh and Connected agents accept a
   grant that holds them. No consent page, registration or metadata offers them,
   so every tracks tool answers `scope_denied` and a rollback stays safe.
2. **Tracks for assistants.** The consent labels and the advertised scopes. This
   release raises the [schema floor](release-floors.md#schema-floor) and the
   tracked floor to the first release, because an older release cannot read a
   grant with a tracks scope.
3. The [Knowledge](knowledge.md) article `keep-a-record` ships with the first
   release. Its text on assistants, and the one in the Privacy Policy, changes
   with the second.

A rollback of the first release leaves the table unread. The migration's down
step refuses while a grant or code holds a tracks scope.

## Files

| Path                                                                                                                                                                        | Change                                                         |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| `apps/server/migrations/00027_track_entries.sql`                                                                                                                            | New: the table, its indexes and grant; the scope checks        |
| `apps/server/sql/tracks.sql`                                                                                                                                                | New: sqlc queries                                              |
| `apps/server/internal/track/`                                                                                                                                               | New: entry type, validation, cursor and store                  |
| `apps/server/internal/trackapi/`                                                                                                                                            | New: routes, mutation chain, errors and the agent facade       |
| `apps/server/internal/app/tracks.go`                                                                                                                                        | New: constructor called from `cmd/server`                      |
| `apps/server/internal/accountapi/export_tracks.go`                                                                                                                          | New: export projection                                         |
| `apps/server/internal/oauthsrv/scope.go`                                                                                                                                    | The two scopes and their canonical order                       |
| `apps/server/internal/mcpapi/tools_tracks.go`                                                                                                                               | New: the five tools                                            |
| `apps/web/app/pages/app/tracks/index.vue`                                                                                                                                   | New: the page                                                  |
| `apps/web/app/components/tracks/`                                                                                                                                           | New: the components the page design names                      |
| `apps/web/app/composables/tracksApi.ts`, `useTracks.ts`                                                                                                                     | New: requests and list state                                   |
| `apps/web/app/i18n/tracks.ts`                                                                                                                                               | New: copy in both languages                                    |
| `apps/web/app/components/projects/ProjectTracks.vue`                                                                                                                        | New: linked entries in the project editor                      |
| `apps/web/app/components/app/AppShell.vue`, `AccountMenu.vue`, `i18n/shell.ts`, `i18n/locale.ts`, `i18n/meta.ts`, `i18n/consent.ts`, `i18n/legal-vi.ts`, `i18n/legal-en.ts` | Navigation, route locale, title, scope labels and privacy text |

## Tests

| Test                                                    | Proves                                                                                                                |
| ------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `apps/server/internal/track/validate_test.go`           | Every field rule, both bounds of each, control characters, duplicate technologies, non-`https` links, size sum        |
| `apps/server/internal/track/store_test.go`              | Entry and byte limits under concurrent creates; list order, each filter alone and combined, cursor paging             |
| `apps/server/internal/trackapi/routes_test.go`          | Each route's success shape, `ETag`, `Location`, strict query and body decoding, methods                               |
| `apps/server/internal/trackapi/adversarial_test.go`     | Another account's entry and project answer as missing; no session is `401`; missing CSRF or Origin is `403`           |
| `apps/server/internal/trackapi/native_test.go`          | A mobile app session uses all five operations as the owner; a cookie beside its token is `401`; off, it opens nothing |
| `apps/server/internal/trackapi/writesafety_test.go`     | `If-Match` missing, malformed and stale; idempotent replay; key reuse with another body                               |
| `apps/server/internal/trackapi/project_link_test.go`    | A project deletion clears `projectId` and keeps the entry; a stale save answers `project_not_found`                   |
| `apps/server/internal/trackapi/agent_test.go`           | Each tool's scopes, a grant without them, a grant narrowed mid-request, `updatedBy`, `projects:read` on a link        |
| `apps/server/internal/mcpapi/track_tools_test.go`       | The tool registry, argument names, closed error codes, and that no tracks tool reaches a resume                       |
| `apps/server/internal/accountapi/export_tracks_test.go` | The export holds every entry in order; account deletion removes them                                                  |
| `apps/server/migrations/track_entries_test.go`          | Constraints, grants, the foreign-key index, scope strings both checks accept, and the guarded down step               |
| `apps/server/internal/publicapi/tracks_absent_test.go`  | No public response of a resume whose owner has entries contains an entry field or id                                  |
| `docs/api/test/tracks.test.ts`                          | The OpenAPI operations, closed schemas and error lists                                                                |
| `apps/web/test/tracks/*.test.ts`                        | Field validation, the text to description conversion, merge rules, filter and address state, catalog parity           |
| `apps/web/e2e/tracks.spec.ts`                           | Create, edit, filter, delete, start a project, add to a project, at 390 and 1440 px in both languages; axe            |

## Documents that change with implementation

[Product](product.md) and [security](security.md) (the scope lists),
[ADR 0018](../adr/0018-mcp-agent-access.md) (a history line for the scopes),
[MCP guide](mcp-guide.md) and [its copy](mcp-guide-copy.md) (the tool count and
what an assistant can read), [MCP owner workflow](mcp-owner-workflow.md) (the
registry), [localization](localization.md) (the route list),
[shell](ui/shell-and-editor.md), [projects workspace](ui/projects.md),
[architecture](../architecture.md), and the
[AC-TRACK rows](../plans/traceability/ac-track.md).
