# AC-RT traceability rows

Three acceptance-criterion rows with the `AC-RT-` prefix. See
[README.md](./README.md) for states and ownership rules.

| ID        | Spec clause | Statement                                                                                                                  | Phase/task | Test / UAT reference                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| --------- | ----------- | -------------------------------------------------------------------------------------------------------------------------- | ---------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| AC-RT-001 | §8          | SSE connection and reconnect always refetch; polling repairs transport failure without losing editor work or viewer scroll | 6.1, 6.2   | PROVEN; `internal/realtime/listener_test.go`, `internal/realtimeapi/service_test.go`, `internal/store/realtime_test.go`; web `test/editor/realtime.test.ts`, `realtime-page.test.ts`, `coordinator.test.ts`, and `test/public-render/hydration.test.ts`; `make dev-https-publish-check`: cross-tab and public refresh, preserved scroll; Phase 8 `coordinator.test.ts` exercises realtime adoption before opaque-upload success for equal and strictly newer revisions, plus template child advancement and recovery across reads, retries and stale winners. |
| AC-RT-002 | §8          | Unpublish, rename, and delete close public streams before success and deny subsequent live reads, including cached JSON    | 6.1, 6.2   | PROVEN; `TestRealtimePublicMutationClosesStreamAndRejectsCachedJSON` covers HTTP unpublish, rename, delete, and agent delete; `TestPublicStreamOmitsOwnerMetadataAndClosesBeforeRevocationCompletes`; `make dev-https-publish-check`: automatic public 404 after unpublish                                                                                                                                                                                                                                                                                    |
| AC-RT-003 | [tools contract](../../design/proposal-tools-contract.md#owner-frame) | Each committed proposal change sends one owner frame without content or event ID; public streams and the preview-card scheduler never receive it | v0.10 | PLANNED; none yet |

Paths under `internal/` are in `apps/server/`; web test paths are in
`apps/web/`. [The realtime runbook](../../runbooks/realtime.md) records commands
and the local connection measurement. Hosted resource and edge evidence belongs
to Phase 10.

The existing rows prove the local implementation. The accepted
[scaling contract](../../design/scaling/admission.md) adds cross-replica
admission, revocation and reconnect checks (R2/R3/R6) plus hosted loss/reconnect
proof; its runtime schema was removed by ADR 0005 and is kept as a design
reference. Those extensions remain pending for AC-RT-001 and AC-RT-002; they add no SSE
frame.
