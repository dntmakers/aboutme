# AC-MCP traceability rows

Twenty-nine acceptance-criterion rows use the `AC-MCP-` prefix. The first ten
have recorded proof. CIMD rows are `LANDED`. The change review rows have
landed with their proof pending, and each assistant review row names its state.
The design clause column names the amended Approved v4 clause
([product](../../design/product.md#agent-access),
[API](../../design/api.md#agent-access-and-the-bearer-world),
[security](../../design/security.md#agent-authorization-and-the-bearer-world),
[data](../../design/data.md#relational-model),
[web](../../design/web.md#agent-consent-and-connected-agents)) whose rationale
is [ADR 0018](../../adr/0018-mcp-agent-access.md). The current mechanism lives
in the implementation and [architecture](../../architecture.md); numeric limits
remain in the approved [budgets](../../design/budgets.md). See
[README.md](./README.md) for matrix rules and the full prefix index.

| ID         | Design clause                      | Statement                                                                                                                                                                                                                       | Phase/task             | State  | Test / acceptance reference                                                               |
| ---------- | ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- | ------ | ----------------------------------------------------------------------------------------- |
| AC-MCP-001 | OAuth: registration                | Dynamic client registration enforces the M1 name/URI grammar and bounds, stores no secret, and garbage-collects idle clients in bounded sweeps                                                                                  | PM T00/T01/T03/T04     | PROVEN | `oauthsrv/clients*_test.go`; M9 proof                                                     |
| AC-MCP-002 | OAuth: authorize and consent       | Authorize validates client, exact redirect URI, scopes, and S256 challenge before any redirect; consent is explicit, revalidated server-side, and skip-safe                                                                     | PM T02/T05/T10         | PROVEN | `oauthsrv/{authorize,consent}_test.go`; web consent tests; M9                             |
| AC-MCP-003 | OAuth: codes                       | Codes are digest-only, 60-second, single-use under a row lock, bound to client/user/scopes/challenge/URI; replay revokes every token issued from the code                                                                       | PM T01/T03/T05/T06     | PROVEN | Migration/store contracts; `oauthsrv/token_endpoint_test.go`                              |
| AC-MCP-004 | OAuth: tokens                      | Tokens are digest-only with 1-hour access and 30-day rotating refresh families; superseded reuse revokes the family; revocation kills grant and families together                                                               | PM T01/T03/T06         | PROVEN | `oauthsrv/{token_endpoint,revoke}_test.go`; M9 revoked-token 401                          |
| AC-MCP-005 | OAuth: discovery                   | RFC 8414/9728 metadata derives only from the canonical origin, and an unauthenticated `/mcp` request returns the 401 bootstrap pointer                                                                                          | PM T07                 | PROVEN | `oauthsrv/metadata_test.go`; `mcpapi/server_test.go`                                      |
| AC-MCP-006 | Security: bearer boundary          | `/mcp` and the token-world endpoints never read cookies; absent, malformed, expired, revoked, superseded, and cross-user tokens fail byte-identically closed                                                                    | PM T07/T08             | PROVEN | `mcpapi/{bearer,server}_test.go`; M9 closed 401                                           |
| AC-MCP-007 | Tools: editor parity minus publish | Fifteen tools enforce applicable scope, bounds, validation, and ownership identically to REST; all twelve mutations also share sanitizing, caller idempotency, and CAS; no publish, unpublish, or public-read tool is reachable | PM T08/T13             | PROVEN | `mcpapi/server_test.go`; `resumeapi/agent*_test.go`; M9 exact-retry proof                 |
| AC-MCP-008 | Bounds: rate and caps              | Register/token/tool-call rates, the 4-concurrent cap, the 10-grant cap, and the 4 MiB body cap enforce the M5 budgets with bounded key stores and Retry-After                                                                   | PM T05/T09             | PROVEN | `oauthsrv/{clients,rate}_test.go`; `mcpapi/server_test.go`                                |
| AC-MCP-009 | Web: consent and connected agents  | When agent access is enabled, consent and Connected agents render client data as text, act through the session/CSRF chain, and revoke grants visibly; when disabled, settings hides the block and makes no grant request        | PM T02/T10/T11; PF T05 | PROVEN | OAuth session HTTP and web consent/grant tests; PF capability-gating tests; M9 revocation |
| AC-MCP-010 | Verification: end-to-end proof     | One native HTTPS Playwright process proves register→authorize→consent→exchange→build→editor-visible→revoke→rejected with zero error counters                                                                                    | PM T12                 | PROVEN | `deploy/dev-https-browser/mcp.spec.ts`; `make dev-https-mcp-check`                        |

## Client metadata documents

These rows are `LANDED`. Test sources exist; a cited CI run, independent
review, and hosted HTTPS proof execution remain required. The owner production
proof with Claude Code passed on 2026-10-14; hosted Claude remains unproven.

| ID | Design clause | Statement | State | Test / acceptance reference |
|-|-|-|-|-|
| AC-MCP-011 | CIMD: configuration and storage | Startup flag defaults off; production refuses the stub; exact nullable URLs retain UUID foreign keys and refuse destructive down while present | LANDED      | `config/cimd_test.go`; `migrations/cimd_test.go` |
| AC-MCP-012 | CIMD: fetch | URL grammar, full address refusals, pinned TLS, closed documents, deadlines, cache and bounded admission fail closed | LANDED      | `oauthsrv/cimd_test.go`; `oauthsrv/cimd_fetch_test.go` |
| AC-MCP-013 | CIMD: authorization | Reads and denial write no row; approval commits client, grant and code together; loopback always shows consent; token operations never fetch or accept internal UUID aliases | LANDED      | `oauthsrv/cimd_authorization_test.go`; token and consent tests |
| AC-MCP-014 | CIMD: interface | Both languages lead with the isolated host, quote the name, warn for loopback, and name the redirect hostname; Settings shows the host | LANDED      | Web authorize, consent and connected-agent tests; `mcp-ts-sdk.spec.ts` phone and desktop proof source; execution pending |
| AC-MCP-015 | CIMD: deployment and proof | Default off; older binary startup checks stopped-app URL rows and MCP configuration; trusted HTTPS SDK proof and owner enablement proof | LANDED      | `deploy/vn/scripts/cimd-rollback-test.sh`; VN safety/failure tests; `mcp-ts-sdk.spec.ts` CIMD flow; owner production proof passed 2026-10-14 with Claude Code 2.1.296 (consent, list and read, reconnect with consent and one grant, refresh after expiry, Settings revoke then refused request and refresh); hosted Claude proof pending |

These rows cover change review
([design](../../design/change-review.md),
[tools](../../design/proposal-tools-contract.md)).

| ID | Design clause | Statement | State | Test / acceptance reference |
|-|-|-|-|-|
| AC-MCP-016 | [tools contract](../../design/proposal-tools-contract.md#tools-under-effective-review) | With review effective on a published resume, none of the 31 tools changes its revision or any public output, and an agent operation without a review policy is refused | LANDED | `TestReviewRelease_NoToolChangesAnythingPublic`, `TestReviewProject_StaysUnderReviewWhileAPendingLinkIsStale`, `TestEveryAgentWriteDeclaresItsReviewPolicy`, `TestAgentWriteWithoutAPolicyFailsClosed`, `TestWriteWithoutATransitionCannotSaveUnderReview`; the live-database tests have not run |
| AC-MCP-017 | [tools contract](../../design/proposal-tools-contract.md#results) | With the flag off, the registry, schemas, instructions and results equal the release before; with it on, writes report `outcome` and reads report `review` and the calling grant's own `view` | LANDED | `TestChangeReviewOff_ToolsAndTheirShapingKeepTheirBytes`, `TestChangeReviewOff_RealHandlersAnswerAsBefore`, `TestChangeReviewOn_WritesReportWhetherTheySaved`, `TestChangeReviewOn_ReadsCarryTheAssistantsView`, `TestAgentReadsShowOnlyTheCallingGrant`; the live-database tests have not run |
| AC-MCP-018 | [merge contract](../../design/proposal-merge-contract.md#merging-a-tool-call) | A tool call edits the assistant's own view, keeps unrelated changes separate, joins related parts, starts a new change over a moved part, and gives each touched change a new sequence number | LANDED | `TestGeneratedProposalsKeepTheirRules` and the merge cases in `internal/proposal`, `TestToolsEditTheAssistantsOwnView`; the live-database tests have not run |
| AC-MCP-019 | [proposal contract](../../design/proposal-contract.md#accept) | Accept writes exactly the parts and sequence numbers the owner saw, in one revision after one checkpoint, or nothing; a changed or stale selection is refused, and no agent reaches a proposal route | LANDED | `TestAcceptSavesTheSelectedChangesOnce`, `TestDecisionRefusalsWriteNothing`, `TestAcceptRacesTheOtherWriters`, `TestRelatedChangesAreDecidedTogetherAfterTheOwnersRevert`, `TestProposalRoutesRefuseAgents`; the live-database tests have not run |
| AC-MCP-020 | [tools contract](../../design/proposal-tools-contract.md#list_proposals) | An assistant reads the state and outcome of its own grant's proposals for 7 days, never values, another assistant's proposals or the review setting | LANDED | `TestListProposalsFollowsEachOutcome`, `TestAgentReadsShowOnlyTheCallingGrant`, `TestReviewStolenToken_ReachesNoOtherProposalOrOwnerPower`, `TestListProposals_NeedsTheReadScopeAndReturnsOutcomes`; the live-database tests have not run |

These rows cover the assistant review features
([design](../../design/assistant-review.md),
[sources](../../design/proposal-sources.md),
[client proofs](../../design/assistant-client-proofs.md)).

| ID | Design clause | Statement | State | Test / acceptance reference |
|-|-|-|-|-|
| AC-MCP-021 | Assistant review: guide registry | Each guide returns byte-equal text through its prompt and `get_guide` in both languages, at most 16 KiB, with one closed `language` argument and Vietnamese as the default | LANDED | `TestText_IsTheBlocksInOrderJoinedByOneEmptyLine`, `TestServer_PromptAndToolReturnTheSameGuideBytes`, `TestServer_EveryPromptTakesOnlyTheLanguage`; no hosted run yet |
| AC-MCP-022 | Assistant review: prompts | A wrong or extra prompt argument answers `-32602` without repeating the input; prompts advertise no list change; `prompts/get` spends the tool allowance | LANDED | `TestServer_PromptRefusalsNeverRepeatTheInput`, `TestServer_EveryPromptTakesOnlyTheLanguage`, `TestServer_PromptGetSpendsTheToolAllowance`; no hosted run yet |
| AC-MCP-023 | Assistant review: comparison tool | `get_resume_for_comparison` accepts only a resume UUID, returns plain text lines without name, contact details, photo, links or styling, marks hidden entries and stores nothing | LANDED | `TestCompare_ReturnsOnlyTheComparisonForm`, `TestServer_GuideAndComparisonInputsAreClosed`, `TestServer_ComparisonReadsOneResumeAndNeedsTheReadScope`; no hosted run yet |
| AC-MCP-024 | Assistant review: tool registry | The registry has 30 tools, and 31 with change review on, each with a title and four explicit annotations | LANDED | `TestServer_EveryToolHasATitleAndFourAnnotations`, `TestChangeReviewOn_EveryToolDeclaresItsBehavior`, `TestProjectTools_RegistryListsTheResumeAndProjectToolsExactly`; no hosted run yet |
| AC-MCP-025 | Proposal sources: input | A source is a closed kind and a bounded one-line note; a refused note saves nothing and appears in no response, log or row; a direct save stores no source | LANDED | `TestParseSourceNoteRules`, `TestSourceInput`, `TestReviewSources_DirectSaveKeepsNoTrace`; the live-database test has not run |
| AC-MCP-026 | Proposal sources: claims | The server marks every added achievement line, number and fact without a source by the fixed rules, and an older claim never takes a later call's source silently | LANDED | `TestDetectDescriptionLines`, `TestNumbersIn`, `TestDetectFactsAndEntries`, `TestDetectProject`, `TestClaimsKeepTheirSourceAcrossCalls`, `TestAddingCallDoesNotSourceAnOlderClaim`; no hosted run yet |
| AC-MCP-027 | Proposal sources: storage | Claims share the proposal's lock, limits, export and deletion; a missing or outdated value is detected again on read without a write | LANDED | `TestReviewSources_ResumeClaimsAreStoredListedAndCleared`, `TestReviewSources_ClosingLeavesNoClaims`, `TestReviewSources_WithdrawalAndDeletionLeaveNoClaims`, `TestDecisionsLeaveNoClaimsOfClosedChanges`, `TestProposalSourcesMigrationUpDownUp`, `TestExportCarriesPendingProposals`; the live-database tests have not run |
| AC-MCP-028 | Proposal sources: review screen | Each change lists its new content in both languages, unsourced first, says the assistant named the source, and accept works with or without one | OPEN | None yet |
| AC-MCP-029 | Client proofs | Hosted Claude and ChatGPT each complete a review and a comparison, and no marker or phrase of the pasted job post is in the account export | OPEN | None yet; a person runs the proof |
