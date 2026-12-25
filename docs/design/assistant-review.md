# Review with your own AI

Status: designed 2026-12-25 and decided as written below. The guides, prompts,
`get_guide`, the comparison tool and the tool annotations are implemented; the
web guide copy and the client proofs are not. It designs roadmap version
[v0.11](../plans/roadmap.md#v011-review-with-your-own-ai) on top of the
[MCP decision](../adr/0018-mcp-agent-access.md) and
[assistant proposals](change-review.md#proposals-and-parts).

The owner's own assistant reviews one resume or compares it with a job post, and
proposes changes the owner accepts or rejects. aboutme supplies the method and
the data. It runs no model, gives no score, and never receives the job post.

| Page                                                  | Owns                                                     |
| ----------------------------------------------------- | -------------------------------------------------------- |
| This page                                             | Guide registry, `get_guide`, the comparison tool, errors |
| [Guide text](assistant-review-text.md)                | Every guide's full text in Vietnamese and English        |
| [Proposal sources](proposal-sources.md)               | The evidence rule, claim detection, storage and marks    |
| [Assistant client proofs](assistant-client-proofs.md) | Claude and ChatGPT proofs, and the ChatGPT directory     |

## Guide registry

A guide is a fixed text that tells an assistant how to do one task. Every guide
follows these rules, including guides added later.

| Rule      | Value                                                                                                                               |
| --------- | ----------------------------------------------------------------------------------------------------------------------------------- |
| Reach     | Each guide is one MCP prompt and one value of the `get_guide` tool's `guide` input. Both return the same bytes from one Go function |
| Name      | `verb_object` in lower snake case, English, at most 40 characters, the same string in the prompt and the tool                       |
| Title     | One string holding both languages, Vietnamese first: `Đánh giá CV / Review a resume`                                                |
| Arguments | Exactly one, `language`, optional. No guide takes an id, a role, a name or free text                                                |
| Language  | `vi` or `en`. An absent argument means `vi`, the site's default. Any other value is refused                                         |
| Content   | The shared rules for that language, then the guide's own sections. The same for every caller: no account data, date or link         |
| Size      | At most 16 KiB of UTF-8 per guide and language                                                                                      |
| Access    | Any valid token, whatever its scopes, because the text is public in the repository. The tools a guide names keep their own scopes   |
| Storage   | Nothing. A call writes no row and logs only what every MCP call logs                                                                |

The guides here:

| Guide              | Title                                                     | Text files, in order               |
| ------------------ | --------------------------------------------------------- | ---------------------------------- |
| `review_resume`    | `Đánh giá CV / Review a resume`                           | `rules`, `review_resume`, `rubric` |
| `compare_job_post` | `So sánh CV với tin tuyển dụng / Compare with a job post` | `rules`, `compare_job_post`        |

**Why one closed argument.** The [MCP prompt specification][prompts] lets an
argument hold any string, so an open argument such as a target role is a place
to send job post text. The assistant asks for the resume, the role and the post
in the conversation, where they stay. A resume id would also be hard for a
person to type in a client's prompt form.

**Which language.** `language` chooses the language of the guide, not of the
answer. The guide tells the assistant to answer in the owner's language and to
write resume text in the resume's language
([localization](localization.md#resume-language)).

### Text assembly

`apps/server/internal/assistantguide/text/` holds one Markdown file per block
and language, named `{block}.{language}.md`: `rules.vi.md`, `rules.en.md`,
`rubric.vi.md` and so on. Each file ends with one newline. A guide is its blocks
in table order, joined by one empty line. Nothing is substituted, trimmed or
added. The files are the source; [guide text](assistant-review-text.md) links
them.

### Prompts

`prompts/list` returns every guide with its name, title, description and the
`language` argument. `prompts/get` returns the description and one message: role
`user`, one text block holding the guide.

| Prompt             | Description                                                                                                                        |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------- |
| `review_resume`    | `Đánh giá một CV theo cấu trúc, bằng chứng, độ dài và ngôn ngữ. / Review one resume for structure, evidence, length and language.` |
| `compare_job_post` | `So sánh một CV với tin tuyển dụng bạn dán vào cuộc trò chuyện. / Compare one resume with a job post you paste in the chat.`       |

The `language` argument's description is
`vi hoặc en, để trống là tiếng Việt / vi or en, empty for Vietnamese`.

A wrong `language`, an argument with any other name, and an unknown prompt
answer JSON-RPC error `-32602`, as the specification asks. The message for the
first two is exactly `validation_failed`; it never repeats the input.

The server sets the prompts capability to an empty `PromptCapabilities`. The Go
SDK otherwise advertises `listChanged`, and a client that then listens for
changes holds a request open ([ADR 0018](../adr/0018-mcp-agent-access.md)). The
server offers no argument completion.

`prompts/get` spends the same per-token and per-user allowance as a tool call.
`prompts/list` spends what `tools/list` does.

### `get_guide`, for clients without prompts

A client decides whether to show MCP prompts. [Claude][claude-build] lists
prompts among the features it supports. OpenAI's [MCP server page][openai-build]
describes tools and server instructions and does not mention prompts, so
ChatGPT's support is unverified and this tool is the path there.

| Part        | Value                                                                                                                                                    |
| ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Title       | `Get an aboutme guide`                                                                                                                                   |
| Description | `Return aboutme's own guide for one task as text. Use it before reviewing a resume (review_resume) or comparing one with a job post (compare_job_post).` |
| Input       | `guide`, required, one of the registry names; `language`, optional, `vi` or `en`. Both are JSON Schema enums; no other property is allowed               |
| Output      | `guide`, `language`, `text`                                                                                                                              |
| Scope       | None beyond a valid token                                                                                                                                |
| Errors      | `validation_failed`, `rate_limited`, `agent_access_unavailable`                                                                                          |

The server instructions begin with one new sentence, ahead of today's text:
`For a resume review or a job post comparison, call get_guide first and follow it.`
OpenAI asks for the most important details in the first 512 characters. A new
guide adds its task to this sentence and to the tool description.

MCP resources are not offered. The [specification][resources] leaves their use
to the host application, so they would add a third path without reaching more
clients.

## Comparison tool

`get_resume_for_comparison` returns one resume as plain text lines, so an
assistant can line it up with a job post held in the conversation.

| Part        | Value                                                                                                                                  |
| ----------- | -------------------------------------------------------------------------------------------------------------------------------------- |
| Title       | `Get a resume for comparison`                                                                                                          |
| Description | `Return one resume as plain text lines for comparing with a job post in this conversation. Takes only the resume id. Records nothing.` |
| Input       | `resume_id`, required, a UUID of 36 characters. No other property is allowed                                                           |
| Scope       | `resumes:read`                                                                                                                         |
| Errors      | `validation_failed`, `not_found`, `scope_denied`, `rate_limited`, `agent_access_unavailable`                                           |

The input is the whole defence for the job post: a value that is not a UUID is
refused before any read, and there is no second field. The tool writes nothing.

It reads what `get_resume` reads for the same grant, so an assistant with a
pending proposal compares its own
[view](change-review.md#what-the-assistant-sees).

```json
{
  "resume_id": "018f5b6a-9a3e-7c21-8b1e-000000000001",
  "revision": "12",
  "title": "Backend 2026",
  "language": "en",
  "headline": "Backend engineer",
  "sections": [
    {
      "section_key": "work",
      "section_type": "work",
      "heading": "Experience",
      "entries": [
        {
          "entry_id": "018f5b6a-9a3e-7c21-8b1e-000000000002",
          "hidden": false,
          "title": "Backend Engineer",
          "organization": "A fintech startup",
          "start": "2022-03",
          "end": "present",
          "lines": ["Cut payment latency from 900 ms to 300 ms with Go."]
        }
      ]
    }
  ]
}
```

- Sections follow the resume's own order: the main column, then the sidebar.
  `heading` is the display name, or an empty string when it has none.
- `title` and `organization` come from the entry's own fields: job title and
  employer; degree and school; certificate title and issuer; project or custom
  title and subtitle; skill or language name, with no organization. A profile
  entry has neither.
- `start` and `end` are `YYYY-MM`, `YYYY` or `present`. A certificate's date is
  its `start`. An absent value is omitted, as is an empty `title`,
  `organization` or `lines`.
- `lines` is the entry's rich text without markup: one string per paragraph,
  line break or list item, in order, nested items after their parent, white
  space collapsed, empty lines dropped. Link text stays; link targets do not.
- Hidden entries are included and marked, because showing one is often the best
  change.
- The full name, contact details, photo, links, levels, icons and styling are
  left out. A comparison does not need them, and every read goes to the AI
  service the owner chose.

There is no size cut: the form is always smaller than the `get_resume` result
for the same resume, and a silent cut would make a comparison wrong.

## Limiting a review to one resume

Grants are account-wide ([ADR 0018](../adr/0018-mcp-agent-access.md)), so the
server cannot know which resume the owner named. The limit has two parts:

- **The guide** tells the assistant to settle one resume with the owner first,
  and to read or change no other unless the owner asks for it by name.
- **The tools** return and change one resume per call, by id.

A hostile job post can still try to steer an assistant into other calls. The
server rules hold without the assistant's help: no tool publishes, accepts a
proposal, reads another account, or writes past review on a published resume
under review.

## Security

| Attacker               | Invariant                                                                                                                                                                    |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Hostile job post       | It reaches the assistant only through the conversation. No guide argument and no comparison input accepts its text. The guide names it as data, and server rules stand alone |
| Hostile resume text    | It returns as data in tool results, as today. Guide text is fixed at build time and never contains account text, so resume text cannot appear inside a guide                 |
| Stolen MCP token       | The comparison returns less than `get_resume` returns to the same token. Guides are public text                                                                              |
| Another signed-in user | The comparison read is scoped to the token's account; another account's id answers `not_found`                                                                               |
| Flood                  | Guide and comparison calls spend the existing tool allowance and request slots                                                                                               |

What the server cannot do is recognize job post text that an assistant copies
into a resume entry. The guide forbids it, the owner sees every proposed line,
and the [client proof](assistant-client-proofs.md) looks for a marker string.

## Tool registry

The registry holds 30 tools, `get_guide` and `get_resume_for_comparison` among
them, and 31 with `list_proposals` while [change review](change-review.md) is
on. The closed error vocabulary does not change; the
[evidence rule](proposal-sources.md) adds none either.

Every tool gains a title and the four annotations. [Claude][claude-review] and
[OpenAI][openai-build] use them to decide when to ask the person first.

| Tools                                                                                                                                                                                                                                                                                | Read only | Destructive | Open world | Idempotent |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --------- | ----------- | ---------- | ---------- |
| `list_resumes`, `get_resume`, `get_photo`, `list_projects`, `get_project`, `list_proposals`, `get_guide`, `get_resume_for_comparison`, `get_skill_evidence`, `list_track_entries`, `get_track_entry`                                                                                 | true      | false       | false      | true       |
| `create_resume`, `create_project`, `create_track_entry`                                                                                                                                                                                                                              | false     | false       | false      | false      |
| `link_project`                                                                                                                                                                                                                                                                       | false     | false       | true       | true       |
| `delete_resume`, `update_resume_metadata`, `upsert_entry`, `delete_entry`, `update_section`, `update_structure`, `update_personal_details`, `update_customization`, `upload_photo`, `update_photo_crop`, `delete_photo`, `update_project`, `delete_project`, `refresh_project_entry` | false     | true        | true       | true       |
| `update_track_entry`, `delete_track_entry`                                                                                                                                                                                                                                           | false     | true        | false      | true       |

A write that replaces or removes stored text is marked destructive. A write that
can change a published page is marked open world, because without review it is
public at once and an annotation cannot depend on one resume's setting. A tracks
write is not open world: an entry never reaches a public page.

Titles are the tool name in words, sentence case: `List resumes`,
`Add or replace an entry` for `upsert_entry`, `Upload a photo`. They are
English, like tool names and descriptions, because the protocol carries one
title and the client shows it.

## Files

| Path                                                       | Content                                                                                |
| ---------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `apps/server/internal/assistantguide/guide.go`             | Names, languages, titles, descriptions, and `Text(name, language)`; embeds `text/*.md` |
| `apps/server/internal/assistantguide/text/*.md`            | The blocks                                                                             |
| `apps/server/internal/resumetext/lines.go`                 | Rich text to plain lines; also used by the evidence rule                               |
| `apps/server/internal/resumetext/comparison.go`            | A resume document to the comparison form                                               |
| `apps/server/internal/mcpapi/prompts.go`                   | Registers one prompt per guide                                                         |
| `apps/server/internal/mcpapi/tools_guide.go`               | `get_guide`                                                                            |
| `apps/server/internal/mcpapi/tools_comparison.go`          | `get_resume_for_comparison`                                                            |
| `apps/server/internal/mcpapi/tool_annotations.go`          | One table of titles and annotations, applied at registration                           |
| `apps/server/internal/mcpapi/server.go`, `instructions.go` | Prompts capability, `prompts/get` admission, the new first sentence                    |
| `apps/web/app/i18n/guide.ts`                               | The guide page copy below                                                              |

No table, route, scope, consent text or OpenAPI change comes from this page.

## MCP guide copy

The in-app [MCP guide](mcp-guide-copy.md) gains these lines with the release
that ships each one.

- What your assistant can do, a new last item under Can
  - vi: Đánh giá một CV hoặc so sánh CV với tin tuyển dụng theo hướng dẫn của
    aboutme.vn. Tin tuyển dụng ở lại trong cuộc trò chuyện với trợ lý;
    aboutme.vn không nhận nội dung đó.
  - en: Review a resume, or compare it with a job post, using aboutme.vn's
    guide. The job post stays in your chat with the assistant; aboutme.vn does
    not receive it.
- Try a request, new examples
  1. - vi: Đánh giá CV “Backend 2026” của tôi theo hướng dẫn của aboutme.
     - en: Review my resume “Backend 2026” with the aboutme guide.
  2. - vi: So sánh CV “Backend 2026” của tôi với tin tuyển dụng này theo hướng
       dẫn của aboutme: (dán tin vào đây)
     - en: Compare my resume “Backend 2026” with this job post using the aboutme
       guide: (paste the post here)
- Try a request, a note under the examples
  - vi: Kết quả là gợi ý, không phải điểm số. Hãy kiểm tra từng ý trước khi
    dùng.
  - en: The result is advice, not a score. Check each point before you use it.

## Tests

- Every guide, in each language: the prompt text, the `get_guide` text and the
  joined files are byte equal; at most 16 KiB; valid UTF-8.
- Each prompt lists exactly one argument, `language`. A test walks the registry,
  so a later guide with another argument fails.
- `prompts/get` with `language` `fr`, with an extra argument, and with an
  unknown name answers `-32602`; the response contains none of the input.
- The initialize result advertises prompts without `listChanged`, and a
  `subscriptions/listen` closes as it does for tools.
- The comparison input schema has exactly one property and refuses others. A
  1,000 character `resume_id` answers `validation_failed` with no store read.
- The comparison result for a resume with every contact type, a photo, links and
  styling contains none of them; hidden entries are marked; nested lists keep
  their order; another account's id answers `not_found`.
- The registry has 30 tools, and 31 with change review on, each with a title and
  four explicit annotations.
- `prompts/get` spends the tool allowance: call 121 in a minute is refused.

## Release order

Each part is one patch release: `review_resume` with `get_guide`, titles and
annotations; the comparison guide and tool; the
[evidence rule](proposal-sources.md); then the
[client proofs](assistant-client-proofs.md) and the guide lines they allow. The
source paragraph of the shared rules ships with the evidence rule, because
`source` is refused as an unknown field before it.

## Decisions

1. **A tool beside the prompts.** Prompt support differs by client; tools are
   what both target assistants support.
2. **One closed argument.** It removes the only guide input that could carry job
   post text.
3. **No scope for guides.** The text is public; a scope check would only add a
   failure.
4. **A separate comparison tool, not an option on `get_resume`.** It returns
   less data and its input can be proved closed.
5. **No match score.** A percentage would be a score of a person, which the
   product never gives.

[prompts]:
  https://modelcontextprotocol.io/specification/2026-07-28/server/prompts
[resources]:
  https://modelcontextprotocol.io/specification/2026-07-28/server/resources
[claude-build]: https://claude.com/docs/connectors/building
[claude-review]: https://claude.com/docs/connectors/building/review-criteria
[openai-build]: https://developers.openai.com/plugins/build/mcp-server
