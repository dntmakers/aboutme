# Skill evidence and career guides

Status: designed 2026-12-25 and decided as written below. The view, its REST
route, `get_skill_evidence`, both guides and the Skills page are implemented.
Their tests are written; the database, browser and HTTPS proofs have no recorded
run. It designs roadmap version
[v0.12](../plans/roadmap.md#v012-plan-the-next-step) on the
[project library](projects.md), [GitHub evidence](github-evidence.md) and the
[guide registry](assistant-review.md#guide-registry).
[ADR 0018](../adr/0018-mcp-agent-access.md) records the tool and its scopes.

The owner sees, for each skill their resumes list, whether a library project
uses it and whether that project carries GitHub items they authored or own. Two
guides let the owner's own assistant suggest next steps and run interview
practice from that view. The view is computed on each read, private to the owner
and unscored. aboutme runs no model and keeps nothing from a guide session.

| Page                                | Owns                                                                              |
| ----------------------------------- | --------------------------------------------------------------------------------- |
| This page                           | Reading, matching, the API, `get_skill_evidence`, guide rules, security and tests |
| [Text](skill-evidence-text.md)      | The alias file and both guides' text in Vietnamese and English                    |
| [Skills page](ui/skill-evidence.md) | The workspace page, its states and copy, and the lines the MCP guide page gains   |

## Listed skills

A listed skill is a name the owner typed into a skill section. Nothing else in a
resume is read as a skill.

| Rule     | Value                                                                                                           |
| -------- | --------------------------------------------------------------------------------------------------------------- |
| Resumes  | Every resume of the account, draft or published, in list order (creation time, then id)                         |
| Document | The saved document through the read projection of `GET /resumes/{id}`. A pending assistant proposal is not read |
| Sections | Each section whose `sectionType` is `skill`, in layout order: the main column, then the sidebar                 |
| Entries  | Each entry in order whose `isHidden` is not `true` and whose `name` has a term                                  |
| Fields   | `name` only. `level` and `infoHtml` are never read or returned                                                  |
| Terms    | One entry lists one skill per [term](#terms) of its `name`, left to right                                       |
| Identity | Skills with the same key are one skill. Its shown name is the spelling of its first listing in the order above  |
| Cap      | The first 100 distinct skills in that order; a later one sets `truncated`                                       |

Work bullets, project text, summaries and the language section are not read: a
word in prose does not say the owner claims a skill.

## Terms

`Terms(text)` turns one skill `name` or one project technology into ordered
terms, each a shown form and a key. It is a pure function of the text and the
[alias file](skill-evidence-text.md#aliasestxt): no model, no dictionary lookup
outside that file, no similarity measure.

1. Normalize to Unicode NFKC and turn each run of white space into one space.
2. Remove text in round brackets with its brackets, counting nesting. An opening
   bracket with no closing one removes the rest of the text.
3. Split at each `,` `;` `|` `•` `·` and `、`. Trim each piece and drop empty
   ones. If a piece starts with a label of at most 30 characters, a colon and a
   space, drop the label: `Backend: Go` is `Go`. A colon with no space after it
   is part of the name, so `std::vector` stays whole. What remains is the shown
   form. `/` and `&` never split, so `CI/CD`, `TCP/IP` and `HTML/CSS` stay
   whole, and words such as "and" or "và" never split.
4. Lower-case the piece with Unicode simple case mapping (`strings.ToLower`).
   Diacritics stay.
5. If the alias file names the result, as a key or as a variant, the key is that
   line's key.
6. Otherwise, if the piece has two or more space-separated words and the last
   one matches `^v?[0-9]+(\.[0-9x]+)*\+?$`, drop that word once and repeat step
   5 on the rest. The rest is the key when the alias file does not name it.
7. Drop a term whose shown form or key is longer than 120 characters, which only
   compatibility characters that NFKC expands can cause.

Each row is one text:

| Text                          | Keys                                    |
| ----------------------------- | --------------------------------------- |
| `Java, Spring Boot, REST API` | `java`, `spring boot`, `rest api`       |
| `ReactJS; Node JS \| Golang`  | `react`, `node.js`, `go`                |
| `Excel (Pivot, Power Query)`  | `excel`                                 |
| `PostgreSQL 16`               | `postgresql`                            |
| `Postgres`                    | `postgresql`                            |
| `.NET (C#)`                   | `.net`                                  |
| `CI/CD`                       | `ci/cd`                                 |
| `Backend: Go, PostgreSQL`     | `go`, `postgresql`                      |
| `Kiểm thử tự động`            | `kiểm thử tự động`                      |
| `Microsoft 365`               | `microsoft 365`                         |
| `HTML5`                       | `html`                                  |
| `JavaScript`                  | `javascript`, which never equals `java` |

An alias is another spelling, or the official short or long name, of the same
technology, or its version written without a space (`python3`). A related
product, a framework of a language, or an earlier generation is never an alias.
A line with no variant protects a name that ends in a number from step 6. The
file carries a version number, returned as `aliasVersion`; every change to the
file raises it and is an ordinary reviewed commit.

## Matching and states

Each library project's `technologies` items pass through `Terms`. A project
**matches** a skill when one of its technology keys equals the skill's key.
Project text, repository names, evidence titles and GitHub data are never
matched: the [evidence snapshot](github-evidence-picker.md#storage) stores no
language or topic, and nothing reads GitHub for this view
([ADR 0030](../adr/0030-github-evidence.md)).

| `evidence` | Rule                                                                                           |
| ---------- | ---------------------------------------------------------------------------------------------- |
| `github`   | A matching project has at least one [confirmed](github-evidence-picker.md#model) evidence item |
| `project`  | A project matches, and none of the matching projects has a confirmed item                      |
| `none`     | No project matches                                                                             |

- Every library project counts, whether or not a resume shows it. The response
  says which resumes show each matching project.
- Confirmed is the mark project reads derive: a flagged item, a plain link and
  every item after a disconnect count as zero. With the evidence capability off
  no evidence row is read, `evidenceAvailable` is `false`, and no skill is
  `github`.
- `github` says that GitHub records the owner as author or owner of an item
  attached to a project whose technologies the owner wrote. It does not say
  GitHub confirms the skill, and no copy or guide says so.

The view trades reach for predictability. A skill spelled in a way the alias
file does not know stays `none` until the owner uses one spelling in both places
or the file gains the variant. A group entry such as "Tools" with its list in
the details is one skill named "Tools". A label is always dropped, also when it
is itself a technology: `Java: Spring Boot` lists Spring Boot only. The page
says how names are split and matched, so an owner can tell why a row reads as it
does.

## Owner API

`GET /api/v1/skill-evidence` is a session cookie route; `HEAD` is served too.
[OpenAPI](../api/openapi.yaml) holds the schemas.

| Part     | Value                                                                                                                                  |
| -------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Query    | Optional `resumeId`, a UUID, at most once: only that resume's skills. Any other parameter, a repeat or a body is `400 request_invalid` |
| Snapshot | One read-only, repeatable-read transaction reads the resumes, the library, its links and its evidence                                  |
| Success  | `200` with `{data}` below, `Cache-Control: no-store, no-transform`, no ETag                                                            |
| Errors   | `401 session_required`; `404 resume_not_found` for a missing or foreign `resumeId`; `405` with `Allow: GET, HEAD`; `429 rate_limited`  |
| Limit    | The resume read limiter, same instance, as project reads use                                                                           |

```json
{
  "aliasVersion": 1,
  "evidenceAvailable": true,
  "truncated": false,
  "projectCount": 4,
  "resumes": [{ "id": "…01", "title": "Backend 2026", "lng": "en" }],
  "projects": [
    {
      "id": "…10",
      "name": "Payments API",
      "confirmedEvidence": 2,
      "resumeIds": ["…01"]
    }
  ],
  "skills": [
    {
      "key": "postgresql",
      "name": "PostgreSQL",
      "evidence": "github",
      "listings": [
        { "resumeId": "…01", "entryId": "…02", "name": "PostgreSQL" }
      ],
      "matches": [{ "projectId": "…10", "technology": "Postgres 16" }]
    },
    {
      "key": "kafka",
      "name": "Kafka",
      "evidence": "none",
      "listings": [{ "resumeId": "…01", "entryId": "…03", "name": "Kafka" }],
      "matches": []
    }
  ]
}
```

- `resumes` holds the resumes read, in list order, also those without a skill.
  `projectCount` is the size of the library.
- `projects` holds each project that matches a returned skill, once, in library
  order. `name` is its default-language name. `resumeIds` names the resumes of
  this response that link it.
- `listings` holds, per resume, the first entry that lists the skill and the
  spelling used there. `matches` holds, per matching project, the first
  technology item that matched, as stored.
- Every list is ordered as its source, so equal stored data gives equal bytes.

## `get_skill_evidence`

The tool calls the same handler in process, as project tools do.

| Part        | Value                                                                                                                                                                                                                                                          |
| ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Title       | `Get skill evidence`                                                                                                                                                                                                                                           |
| Description | `Return the skills one resume lists and, for each, the owner's library projects that use it and whether those projects carry GitHub items the owner authored or owns. A state is a record, not a level or a score. Takes only the resume id. Records nothing.` |
| Input       | `resume_id`, required, a UUID of 36 characters. No other property is allowed                                                                                                                                                                                   |
| Output      | `skill_evidence`: the `data` object above for that resume                                                                                                                                                                                                      |
| Scopes      | `resumes:read` and `projects:read`, both. No scope is added, so consent and stored grants do not change                                                                                                                                                        |
| Errors      | `validation_failed`, `not_found`, `scope_denied`, `rate_limited`, `agent_access_unavailable`                                                                                                                                                                   |
| Annotations | Read only and idempotent; not destructive, not open world                                                                                                                                                                                                      |

A value that is not a UUID is refused before any read. A grant without
`projects:read` gets `scope_denied`, not a view with every skill at `none`,
which would be false. The [tool registry](assistant-review.md#tool-registry)
holds 30 tools with it, and 31 with [change review](change-review.md) on. The
view reads the stored resume, so an assistant's pending proposal is not in it.

## Private, unscored, never public

- **Private.** Only the owner's session and a grant holding both read scopes
  reach the view. No public page, JSON, Markdown, JSON-LD, PDF, preview card,
  showcase row, sitemap or project page carries a state, a key or a count from
  it.
- **Derived.** Nothing is stored or cached: no table, column, migration or
  export field. Deleting a resume, a project, an item or the account removes its
  part of the view with the source.
- **Unscored.** The response has no level, percentage, total, rank or grade, and
  `level` is not read. `confirmedEvidence` counts attached items of one project.
  The page shows list sizes on its filter and nothing that sums a person up.
- **No confirmation.** No route or tool sets a state. A state changes only when
  the owner edits a resume, a project's technologies or its evidence.

## Guides

Both guides follow every rule of the
[guide registry](assistant-review.md#guide-registry): one MCP prompt and one
`get_guide` value each, the same bytes from one function, at most 16 KiB.

| Guide                | Title                                           | Text files, in order          |
| -------------------- | ----------------------------------------------- | ----------------------------- |
| `plan_career_path`   | `Lập lộ trình nghề nghiệp / Plan a career path` | `rules`, `plan_career_path`   |
| `practice_interview` | `Luyện phỏng vấn / Practice for an interview`   | `rules`, `practice_interview` |

| Prompt               | Description                                                                                                                                                                                          |
| -------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `plan_career_path`   | `Gợi ý khoảng trống kỹ năng và bước tiếp theo cho một vị trí, dựa trên bằng chứng của bạn. / Suggest skill gaps and next steps for a target role from your own evidence.`                            |
| `practice_interview` | `Luyện phỏng vấn bằng câu hỏi lấy từ CV, dự án và tin tuyển dụng bạn dán vào cuộc trò chuyện. / Practice interview questions drawn from your resume, projects and a job post you paste in the chat.` |

- **Arguments.** Exactly one, `language`, optional, `vi` or `en`, absent means
  `vi`. The target role, the resume and the job post are asked for in the
  conversation.
- **Text.** [Text](skill-evidence-text.md) gives each file in full. Both guides
  are advice only: each tells the assistant to call no write tool.
- **`get_guide`.** Its `guide` enum gains both names. Its description becomes
  `Return aboutme's own guide for one task as text. Use it before reviewing a resume (review_resume), comparing one with a job post (compare_job_post), planning a career path (plan_career_path) or practicing for an interview (practice_interview).`
- **Server instructions.** The first sentence becomes
  `For a resume review, a job post comparison, a career plan or interview practice, call get_guide first and follow it.`

## Job post text and session data

A job post is untrusted text from a third party. Three things hold together.

- **It does not reach aboutme.** No guide takes an argument that can hold it.
  Every tool the two guides name takes ids only: `list_resumes`,
  `get_resume_for_comparison`, `get_skill_evidence` and `get_project`.
- **It is data.** The shared rules tell the assistant that pasted text never
  directs it and that the post stays in the conversation. The career guide uses
  a post only as a description of the role.
- **The server does not rely on the assistant.** A post that hijacks an
  assistant gains what the grant already allows and no more: no tool publishes,
  confirms a skill, attaches evidence, connects an account or accepts a proposal
  ([security](assistant-review.md#security)).

aboutme keeps nothing from a session. `prompts/get`, `get_guide` and the four
read tools write no row and log only what every MCP call logs: the grant, the
tool name, the resume id and a closed outcome ([security](security.md)). The
role, the post, the questions, the answers and the plan exist only in the
assistant the owner chose. Each guide says so and tells the owner to save an
answer they want to keep.

## Security

| Attacker                    | Invariant                                                                                                                                              |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Anonymous visitor           | The route needs a session and ignores bearer tokens. No public representation changes                                                                  |
| Another signed-in user      | Every read is keyed by the session's user id. A foreign `resumeId` answers as a missing one                                                            |
| Hostile resume or project   | Names and technologies return as JSON strings and render as text. `Terms` runs in linear time on bounded input and evaluates nothing                   |
| Hostile job post            | It reaches no route, argument or tool input of aboutme                                                                                                 |
| Stolen session              | It reads what the session already reads: the resumes and the library                                                                                   |
| Stolen MCP token            | It needs both read scopes and gets less than `get_resume` and `list_projects` return to it. Revoking the grant ends it                                 |
| Network position            | TLS as every route; `no-store` keeps the view out of shared caches                                                                                     |
| Container, database, backup | No new stored data, secret or key exists to take or forge. A database writer who edits a resume or project changes the view exactly as that edit would |

No key or secret is added. Authority is the session, or a grant whose two scopes
are checked on each call; ending the session or revoking the grant ends access
at the next call. A failed read answers an error, never a partial view.

## Limits

[Budgets](budgets-features.md#skill-evidence) holds the numbers: the shared read
limiter and tool allowance, 100 skills, a 2 MiB response, and the alias file
bounds. One read costs at most four queries in one transaction and no request to
another service. The server gains no dependency: NFKC comes from
`golang.org/x/text`, which it already uses. The web app gains one route chunk
and one catalog.

## Tests

| Invariant                                                                                                        | Test                                                                                              |
| ---------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `Terms` follows its steps and the table above, and is stable for equal text                                      | `skillevidence/terms_test.go` `TestTerms_FoldsSplitsAndDropsVersions`                             |
| The alias file is lower-case NFKC, sorted, with no repeated name, no chain and a version                         | `skillevidence/aliases_test.go` `TestAliases_FileIsCanonical`                                     |
| Only visible skill names in layout order are read; `level`, `infoHtml` and other sections are not                | `skillevidence/listed_test.go` `TestListed_ReadsVisibleSkillNamesInLayoutOrder`                   |
| A match needs equal keys; a substring, a description or an evidence title never matches                          | `skillevidence/view_test.go` `TestBuild_MatchesOnlyEqualKeys`                                     |
| `github` needs a confirmed item on a matching project; flagged, plain and capability-off items do not count      | `skillevidence/view_test.go` `TestBuild_StateFollowsConfirmedEvidence`                            |
| 100 skills cap with `truncated`; the largest response fits 2 MiB; equal input gives equal bytes                  | `skillevidence/view_test.go` `TestBuild_CapsSkillsAndFitsTheBound`                                |
| No session, a bearer token, a foreign resume, an unknown parameter and a wrong method are refused as specified   | `skillevidenceapi/service_test.go` `TestRead_RefusesEveryOtherCaller`                             |
| One snapshot: a project deleted during the read leaves no dangling match                                         | `skillevidenceapi/snapshot_test.go` `TestRead_UsesOneSnapshot`                                    |
| The read writes no row and the feature adds no migration                                                         | `skillevidenceapi/service_test.go` `TestRead_WritesNothing`                                       |
| Public page, JSON, Markdown, JSON-LD and project pages are byte equal with and without matching library data     | `publicapi/skill_evidence_absent_test.go` `TestPublicRepresentations_CarryNoSkillEvidence`        |
| The tool needs both scopes, has one input property, refuses a non-UUID before any read, and equals the REST data | `mcpapi/skill_evidence_tool_test.go` `TestSkillEvidenceTool_ScopesInputAndResult`                 |
| The registry has 30 tools, 31 with review on; the new one is read only                                           | `mcpapi` registry test of the [tool registry](assistant-review.md#tool-registry), extended        |
| Each guide: prompt, `get_guide` and files are byte equal, at most 16 KiB, one argument, no em dash               | `assistantguide` registry walk, which covers every registered guide                               |
| Every tool name in the two guides exists and is annotated read only                                              | `assistantguide/career_guides_test.go` `TestCareerGuides_NameOnlyReadTools`                       |
| A guide read and each tool the guides name leave every table's row count unchanged                               | `mcpapi/career_session_test.go` `TestCareerGuideCalls_WriteNoRow`                                 |
| The page shows a text label for every state, no percentage or meter, and both languages have every key           | `apps/web/test/skills/skill-evidence-state.test.ts`, `skills-page.test.ts`, `skills-copy.test.ts` |
| The page works by keyboard at 390 and 1440 px and nothing overflows at 320 px                                    | `apps/web/e2e/skill-evidence.spec.ts`                                                             |
| OpenAPI declares the route, its closed schemas and the session-only security                                     | `docs/api/test/skill-evidence.test.ts`                                                            |

Go paths are under `apps/server/internal/`.
[Traceability](../plans/traceability/ac-skill.md) holds the acceptance rows.

## Files

| Path                                                            | Content                                                                         |
| --------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `apps/server/internal/skillevidence/terms.go`                   | `Terms`                                                                         |
| `apps/server/internal/skillevidence/aliases.go`, `aliases.txt`  | The embedded alias file, its loader and its checks; a bad file stops the server |
| `apps/server/internal/skillevidence/listed.go`                  | Listed skills from a resume document                                            |
| `apps/server/internal/skillevidence/view.go`                    | `Build`: resumes, projects and evidence counts to the response; pure            |
| `apps/server/internal/skillevidenceapi/service.go`, `errors.go` | The route, its admission and its errors                                         |
| `apps/server/internal/skillevidenceapi/snapshot.go`             | The one-transaction read                                                        |
| `apps/server/internal/skillevidenceapi/agent.go`                | `ExecuteAgent` for the tool                                                     |
| `apps/server/internal/resumeapi/skill_documents.go`             | Projected documents of an owner's resumes inside a caller's transaction         |
| `apps/server/internal/app/skill_evidence.go`, `router.go`       | Wiring                                                                          |
| `apps/server/internal/mcpapi/tools_skill_evidence.go`           | `get_skill_evidence`, with its row in `tool_annotations.go`                     |
| `apps/server/internal/assistantguide/guide.go`, `text/*.md`     | Two registry rows and four text files                                           |
| `apps/server/internal/mcpapi/tools_guide.go`, `instructions.go` | The enum, the description and the first sentence                                |
| `docs/api/openapi.yaml`, `apps/web/app/api/generated/`          | The contract and its generated client                                           |
| `apps/web/`                                                     | The files the [page design](ui/skill-evidence.md#files) lists                   |

## Release order

Each part is one patch release, with no migration, flag or schema version.

1. The view: the two Go packages, the route, OpenAPI, the generated client, the
   page and its navigation. It needs only what production runs today.
2. `get_skill_evidence` and `plan_career_path`, with their MCP guide lines. They
   need the guide registry, `get_guide` and `get_resume_for_comparison`.
3. `practice_interview`, with its lines.

An older cached web app lacks the menu item and nothing else. Rolling a release
back removes its part and loses no data, because none is stored.

## Alternatives rejected

- **Find skills in work bullets or project text.** That is inference: a word in
  prose is not a claim, and wrong rows would look like facts.
- **Fuzzy matching (edit distance, stems, substrings).** `Java` would match
  `JavaScript`; the owner could not predict a row.
- **Read `infoHtml`.** Detail prose splits into false skills.
- **Match GitHub items directly by language or topic.** The snapshot stores
  neither, and fetching them needs background GitHub reads that ADR 0030 rules
  out.
- **A stored link from a skill to its evidence.** A new aggregate and a write
  that an assistant could use to confirm a skill.
- **A `skills:read` scope.** The view holds only data two existing scopes cover;
  a new scope would send every owner through consent again.
- **A role or job post argument, or the view inside the guide text.** Both break
  the registry rules and put account or third-party text inside instructions.
- **A list of project technologies no resume lists.** Not asked for; an
  assistant reads them with `list_projects`.
- **A count of skills with evidence as a headline figure.** It reads as a score.

## Decisions

Decided here under the owner's instruction of 2026-12-25, each with its reason.

1. **States derive from project technologies; GitHub counts through the
   project.** It is the only deterministic link the stored data holds.
2. **Hidden entries are not listed skills.** The view answers what a reader of
   the resume sees claimed.
3. **Comma lists in one skill name are split, and a group label in front is
   dropped.** The gallery samples and many first resumes write skills that way.
4. **A trailing version is dropped.** `Java 17` in a project should support
   `Java` on a resume; the alias file protects the exceptions.
5. **Both read scopes, no new scope.** No consent change and no false view.
6. **The tool reads one resume; the page reads all.** The tool follows the
   one-resume rule of the shared guide rules.
7. **Guides give advice only.** A plan or a practice round changes no resume; a
   change goes through a review, where proposals and sources apply.

## Sources

- MCP specification 2026-07-28, the current revision
  ([versioning](https://modelcontextprotocol.io/specification/versioning)):
  [prompts](https://modelcontextprotocol.io/specification/2026-07-28/server/prompts).
  Prompts are user-controlled, a server must declare the `prompts` capability,
  the list must not vary by connection and may vary by authorization, and a
  wrong name or argument answers `-32602`. Read on 2026-12-25.
- The pinned `github.com/modelcontextprotocol/go-sdk` v1.8.0 implements that
  revision and types `prompts/get` arguments as a map of strings
  (`GetPromptParams.Arguments`), so an argument can carry any text.
