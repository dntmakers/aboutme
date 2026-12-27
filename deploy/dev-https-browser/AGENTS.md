# HTTPS browser proofs

## Ownership and source map

QA owns proof specs and evidence. Devops owns `Dockerfile`, `run.sh` and its `proof-modes.sh` mode table, the browser image and container runner, and the native macOS runner. Keep a brief within the assigned ownership. QA fixes defects in the assigned proof specs; product defects found by proofs go to the product owner.

|Path|Role|
|-|-|
|`base.Containerfile`|Source for the published browser base image|
|`playwright.config.ts`, `production.config.ts`|Local and explicitly scoped production proof configuration|
|`auth.spec.ts`, `password-auth.spec.ts`, `second-factor.spec.ts`, `totp.spec.ts`|Authentication proof groups|
|`editor.spec.ts`, `entry.spec.ts`, `publish.spec.ts`, `exports.spec.ts`|Editor, entry, publication, and export proofs|
|`public.spec.ts`, `transport.spec.ts`, `privacy.spec.ts`|Public and transport boundaries|
|`shared-review.spec.ts`|Feedback from publish to turn-off|
|`mcp.spec.ts`, `mcp-sdk.spec.ts`, `mcp-ts-sdk.spec.ts`|Agent transport and SDK proofs|
|`host-operations-production.spec.ts`, `host-operations-channel.ts`|Production key rotation proofs and their phase channel|
|`spec-sources.txt`, `proof-shards.mjs`|Closed staged source set and shard membership|
|`run-native.sh`, `install-native.sh`, `native-*.mjs`, `native-certs.sh`|Native macOS runner, browser install, trust admission, test IDs and partial evidence|
|`mcp-native-handoff.sh`|Native browser start and ready wait for `scripts/mcp-owner-workflow.sh`|
|`proof-paths.ts`, `proof-runtime.ts`|Run directories and the native browser fixture that specs share|
|`native-static-test.sh`, `native-static.test.mjs`|Native runner regression tests without a browser|
|`verify-evidence.mjs`, `check-shard-coverage.mjs`|Evidence schema and complete shard coverage|
|`static-test.sh`|Runner, mount, evidence, and shard regression tests|

## Sources, outputs, and cleanup

`scripts/lib/dev-https-browser-stage.sh` stages the allowlisted proof sources from `spec-sources.txt` for read-only mounting. `run.sh` verifies image identity and input mounts, starts the disposable browser, validates bounded evidence, and removes temporary container state. Specs must clean up their exact disposable accounts and resumes, including failure paths.

Evidence contains only the closed fields accepted by `verify-evidence.mjs`; never retain credentials, cookies, resume content, or unrestricted browser logs. `proof-shards.mjs` feeds specs and coverage validators. QA reports evidence paths; the primary owns stack teardown.

The accepted [native admission contract](../../docs/design/local-tooling-simplification.md#native-admission-and-account) uses the owner account only for clean owner-written/reviewed commits, disposable builds/profiles, and explicit test-only environments. A native proof uses profile-only CA trust, excludes WebKit and the exact whole server-rendering journeys, and records partial native evidence. Contributor heads use hosted CI. Preserve full Linux shard coverage and production proof custody; native partial evidence never enters the Linux aggregate. Every spec takes `test` from `proof-runtime.ts` and its paths from `proof-paths.ts`; a new test needs an ID in `native-catalogue.mjs`. No Mac run has accepted the runner, and this guide authorizes none.

This directory is its own pnpm project with `package.json`, `pnpm-workspace.yaml`, and `pnpm-lock.yaml`, outside the root workspace; install it here with `pnpm install --frozen-lockfile --ignore-scripts`. Its `packageManager` pin and install settings must match the root's; `static-test.sh` fails on drift. The image fetches from its lockfile and installs offline with build scripts off.

## Authorities and checks

Read [testing](../../instructions/testing.md), [resource rules](../../instructions/resources.md), [deployment rules](../../instructions/deploy.md), [local check runbook](../../docs/runbooks/local-uat.md), and [native development runbook](../../docs/runbooks/native-development.md). Production proofs require the exact account and scope named by the brief.

`static-test.sh` checks the container runner and `native-static-test.sh` the native runner without real services. Hosted HTTPS proof groups and evidence validators check browser behavior; [verification](../../instructions/verification.md) owns exact-commit results.
