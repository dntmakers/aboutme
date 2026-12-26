# Pull deployment control

## Source map and boundaries

|Path|Role|
|-|-|
|`cmd/aboutme-deploy/`|Host program; `main.go` holds the command table, and each command has its own file|
|`internal/protocol/`|Closed JSON types, strict decoding, canonical bytes, hashes, tags, and times|
|`internal/delivery/`|Pure transitions over delivery state and journals; no files, clock, or processes|
|`internal/sourcehash/`|Hash of what the two commands are built from, and the control version guard|
|`internal/state/`|File access, locks, fence, journal, baseline, and status writes|
|`internal/state/statetest/`|Simulated disk for `state.Files` with failed calls and power cuts, and the shared file contract|
|`internal/admission/`|Admission, enrollment, configuration and polling commands, and the interfaces they need|
|`internal/converge/`|Toolchain directory, `ansible-pull` run, recap, and the no-change proof; no command calls it yet|
|`control/`|Embedded policy, allowed signers, and control versions|

These packages belong to the root `go.mod` module as `danny.vn/aboutme/deploy/vn/pull`. They import nothing from `apps/server` or `deploy/observer/internal`. The program is not installed on production.

## Sources and outputs

`protocol` is the only JSON codec: every durable file, request, and reply passes through `Decode` and `Encode`; only the `delivery` value of the fence uses `DecodeEmbedded`. A new or changed shape changes its design page, its Go type, and `internal/protocol/testdata/examples.json` together. Compute the hashes in that file outside the Go code, for example with `jq -cjS .Request examples.json | sha256sum`, so the tests compare two implementations.

`control/policy.json` and `control/versions.json` hold canonical bytes without a final newline. A null `floor` blocks polling. `control/allowed_signers` holds the owner's public signing key; the operator compares it with a file kept outside every checkout.

## Authorities and checks

Read [implementation](../../../docs/design/production-pull-deploy/implementation.md), [Go interfaces](../../../docs/design/production-pull-deploy/implementation-go.md), [host interfaces](../../../docs/design/production-pull-deploy/implementation-interfaces.md), [host state](../../../docs/design/production-pull-deploy/implementation-state.md), and [protocol](../../../docs/design/production-pull-deploy/protocol.md). [ADR 0026](../../../docs/adr/0026-vietnam-hosted-production.md) owns the hosting choice.

[Go rules](../../../instructions/go.md) and [testing](../../../instructions/testing.md) govern changes. Build, vet, race tests, and golangci-lint run from this directory with its own `.golangci.yml`. `FuzzDecode` in `internal/protocol/` checks that every accepted input encodes to the same bytes.
