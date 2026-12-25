# 0018: MCP agent access

Status: Accepted (2026-09-01; extended 2026-10-13 and 2026-10-14; amended
2026-11-11 for project scopes, implemented in v0.9.9, and 2026-12-25 for guides
and sources, not yet implemented). CIMD is implemented and enabled in
production. The owner proof passed with Claude Code on 2026-10-14; hosted
Claude's CIMD connection remains unverified. CI, independent review, and hosted
HTTPS proof execution remain outstanding.

## Context

The resume API began with one caller: the first-party browser application,
authenticated by an opaque `__Host-` session cookie and fenced by CSRF and
exact-Origin checks.

People already use general-purpose agents to draft and tailor resumes and copy
text between an agent and the editor by hand. The product offers
bring-your-own-agent access instead: the user connects an agent they already
have, and it edits their resumes through the same validated boundary the editor
uses. The product does not ship a first-party AI writing feature, and it does
not host or resell a model.

That raises three questions. What protocol does an arbitrary third-party agent
speak? How does it obtain authority over one account's resumes without a session
cookie? And what may it do with that authority?

## Decision

**One remote Streamable HTTP MCP endpoint.** Agents connect to `/mcp` on the
canonical origin. The handler runs in stateless JSON mode: one JSON-RPC message
per POST, one JSON response, no SSE stream and no server notification. The
server advertises no list-change capability, so no request stays open; a
`subscriptions/listen` a client sends anyway gets the SDK's short event stream,
the acknowledgement and then the result, and closes. There is no local stdio
distribution. The handler is built on the pinned official
`modelcontextprotocol/go-sdk`, so the protocol version and its framing are an
upstream contract.

**A first-party OAuth 2.1 authorization server inside the Go binary.**
`internal/oauthsrv` implements dynamic client registration, the authorize flow,
token issue, rotation and revocation, and the RFC 8414 and RFC 9728 discovery
documents. Authorization is code with PKCE (S256 required, `plain` rejected)
with rotating refresh tokens, for public clients only. An unmodified agent can
discover and connect without a bespoke handshake.

**Client ID Metadata Documents (CIMD).** An MCP client may identify itself with
an HTTPS metadata URL under the approved [CIMD design](../design/mcp-cimd.md).
Dynamic client registration remains available. The extension keeps public
clients, PKCE, account-wide scopes, and the publish boundary. The
[production proof](../design/mcp-guide.md#other-clients) covers Claude Code.

**Editor parity minus publish.** Fifteen tools cover resume lifecycle, content,
and photo operations, and each dispatches into the same validation, sanitizer,
bounds, idempotency, and CAS chain as its REST handler. Shared checks are
factored into functions both callers use; there is no second validation path.
There is no publish, unpublish, or public-read tool. Making a resume public
stays a human decision in the web UI.

**Account-wide scopes.** Consent grants `resumes:read` and `resumes:write` over
the account. Photo tools ride on `resumes:write`. Per-resume grants are not
offered.

**Project scopes.** The account project library
([ADR 0029](0029-account-project-library.md)) is read with `projects:read` and
changed with `projects:write`. A grant made before these scopes exist does not
hold them; a client that requests them is shown the consent page. Seven project
tools join the fifteen resume tools under the same single validation path
([projects contract](../design/projects-contract.md#agents)).

**Guides and comparison.** The server offers fixed guide texts as MCP prompts
and through one read-only tool, `get_guide`, because clients differ in prompt
support. A guide takes only a closed language argument, contains no account data
and needs no scope. `get_resume_for_comparison` takes only a resume id and
returns plain text without contact details. No guide or comparison input can
hold a job post. The server advertises no list-change capability for prompts, as
for tools ([assistant review](../design/assistant-review.md)).

**Named sources.** A write tool whose proposal carries the assistant's own text
accepts an optional source: a closed kind and a short name. The server finds
added achievements, numbers and facts by fixed rules and marks those without a
source for the owner. A missing source never refuses a write
([proposal sources](../design/proposal-sources.md)).

**Skill evidence and career guides.** `get_skill_evidence` returns the
[skill evidence view](../design/skill-evidence.md) of one resume and needs both
`resumes:read` and `projects:read`. No scope is added, so no grant or consent
changes. Two guides, `plan_career_path` and `practice_interview`, are offered as
prompts and through `get_guide` ([guides](../design/skill-evidence.md#guides)).
They take no argument but `language` and tell the assistant to call no write
tool, and aboutme stores nothing from their use. No tool confirms a skill,
attaches evidence or returns a score.

## Alternatives rejected

- **Personal access tokens only.** Every agent would hold a full-authority
  secret in its own storage, revocation would be per token rather than per
  connected agent, and no MCP client discovers it automatically.
- **A separate agent service.** Would duplicate the validation, sanitizer,
  bounds, and CAS chain or add a network hop into the API: a second write
  authority.
- **Per-resume grants.** Makes the tool surface, consent page, and grant table
  depend on resume identity and lifetime, and an agent that creates a resume
  would need a second consent. With a three-resume cap and no publish tool,
  account-wide scopes carry a bounded blast radius.
- **Reusing the session cookie.** The agent would inherit the full account
  surface, including publish and account deletion, and a non-browser client
  would sit inside the CSRF boundary.
- **Guides as MCP resources.** The host application decides whether to use a
  resource, so they add a path without reaching more clients.
- **Open prompt arguments**, such as a target role or a job post. They would
  send the post to the server, which must never hold it.
- **A free text source, or a refusal without one.** Free text is a place for job
  post text; a refusal teaches an assistant to invent a source.

## Consequences

- The public-root registry has four fixed roots for this feature:
  `/.well-known`, `/oauth`, and `/mcp` dispatch to Go, and `/authorize` is the
  Nuxt consent page. Finer paths dispatch inside the Go routers.
- Four bounded tables hold OAuth state: `oauth_clients`,
  `oauth_authorization_codes`, `oauth_grants`, and `oauth_tokens`. Token and
  code material exists only as a 32-byte SHA-256 digest; PKCE verifiers are
  never stored.
- A bearer world runs beside the cookie world. `/mcp`, `/oauth/token`,
  `/oauth/register`, and `/oauth/revoke` never read cookies and have no CSRF
  surface. The authorize and consent surfaces keep the full session, CSRF, and
  exact-Origin chain. An `Authorization` header never relaxes CSRF on a
  cookie-authenticated route.
- Grants and authorization codes bind the account's authentication epoch (ADR
  0017).
- The raw OAuth endpoints and `/mcp` stay outside `docs/api/openapi.yaml`; the
  RFCs and the MCP spec define them. OpenAPI carries only the
  session-authenticated consent and grant operations.
- Publish scope, per-resume grants, confidential clients, a local stdio wrapper,
  and SSE streaming are deferred, not designed away.
- An account that never authorizes an agent sees no change in any route,
  session, or resume behavior.

## History

Former ADR 0026, unchanged in substance.

- 2026-10-13: The owner approved the CIMD extension and its consent copy.
- 2026-10-14: The owner approved the loopback-hostname addition.
- 2026-11-01: Recorded the approved extension and distinguished it from
  implementation and production activation.
- 2026-11-01: Corrected CIMD implementation and production status against the
  recorded Claude Code proof; retained the outstanding verification gaps.
- 2026-11-11: The owner approved project scopes, so a resume grant does not
  silently reach the project library.
- 2026-11-19: Recorded the capability rule after the SDK's default tool-list
  capability let listen requests fill every request slot in production.
- 2026-11-21: [ADR 0031](0031-reviewed-assistant-changes.md) makes assistant
  writes to a published resume under review into proposals the owner accepts,
  refuses `upload_photo` and `delete_resume` there, and adds `list_proposals`,
  the `outcome` result field and two closed errors. The tool surface here
  changes when that ships.
- 2026-12-25: Fixed the tool surface of ADR 0031 in the
  [proposal tools contract](../design/proposal-tools-contract.md). While the
  server's review flag is off, the registry and every result stay as they were.
  With it on, the registry has 23 tools with `list_proposals`, write results
  carry `outcome` and, when proposed, the assistant's `view`, reads carry
  `review`, and the closed errors gain `owner_review_required` and
  `proposal_limit`. An agent operation without a declared review policy is
  refused on a resume under review.
- 2026-12-25: Added guides, the comparison tool and named sources, decided in
  the [assistant review](../design/assistant-review.md) design under the owner's
  instruction to build the roadmap. The registry gains two tools when they ship.
  The [client proofs](../design/assistant-client-proofs.md) record that aboutme
  is not submitted to the ChatGPT directory now.
- 2026-12-25: Added the skill evidence read tool under the two existing read
  scopes and two advice-only guides, so planning a career step or practicing for
  an interview needs no new scope and stores nothing. The tool surface changes
  when they ship.
- 2026-12-25: [ADR 0032](0032-private-tracks.md) adds the `tracks:read` and
  `tracks:write` scopes, so no earlier grant reaches tracks. Storage accepts
  them before consent offers them. With its five tools the registry holds 30.
- 2026-12-25: [ADR 0034](0034-native-app-sessions.md) adds native app sessions.
  "A human decision in the web UI" here means the owner's own session, on the
  web or in the app. An assistant still cannot publish.
- 2026-12-25: Corrected the tool count of the first entry of this date. The
  registry has 30 tools with the review flag off, guides, the comparison tool,
  skill evidence and tracks included, and 31 with it on: `list_proposals` is the
  one more. Tracks never reach a public page, so no tracks tool is under review.
