# Account delete

The host account-deletion procedure works on any eligible release from
**v0.7.9** on. Install the current reviewed host bundle before using it; no
redeploy is needed. The
[host guide](../../deploy/vn/README.md#host-account-deletion) owns installation.
The [operations design](../design/vietnam-host-operations.md) owns execution and
recovery; [ADR 0028](../adr/0028-community-showcase.md) owns the deletion
decision. There is no operator screen or HTTP route. Host helpers installed with
v0.7.9 accept only that release, so on a later release install the current
reviewed host bundle before first use.

## When to use it

Use it after a showcase Report or other abuse establishes a serious breach of
the Terms or a legal duty to act. Deletion is permanent and sends no notice
email. A minor or doubtful report does not justify it. The self-delete path
removes the account, resumes, sessions, grants, and showcase entries together,
enqueues physical media deletion, and reserves its slugs for 180 days.

Also use it for a disposable proof account whose temporary second factor cannot
be removed, identified by its `ABOUTME_TEST_IDENTITY=disposable-proof-account`
marker and the proof's failure evidence.

## Run it

Use a clean, current reviewed `main` checkout. Set `DEPLOY_HOST`; `SSH_PORT`
defaults to 22922. Pin the host key in the operator's SSH known-hosts file from
a trusted source. Unknown or changed host keys refuse access. Before any SSH,
the wrapper refuses a checkout that is unclean, off `main`, or different from
the release repository's `main`. It accepts the release deployed on the host
when that release is v0.7.9 or later. Before sending a request, it checks that
release's eligibility, provenance, and amd64 digests, and that every installed
operation helper and unit matches the checkout. So after any `deploy/vn/host/`
change, install the reviewed bundle from this checkout with
`sudo bash <bundle>/host/install.sh <bundle>` before running the wrapper.
Ordinary installation preserves secrets, flags, and saved requests and refuses
unresolved operations.

```sh
export DEPLOY_HOST=<host>
bash deploy/vn/scripts/operations.sh account-delete show reported-slug
```

Show saves a plan valid for 15 minutes. Its closed JSON has exactly
`schemaVersion`, `requestId`, `kind`, `phase`, `outcome`, `release`,
`expiresAt`, `confirmation`, `action`, `challenge`, and `recoveryCopy`. A usable
plan has `phase:"planned"`, `outcome:"pending"`, the account UUID and sorted
slugs in `action`, and exact confirmation text. Exit 4 means not found and
prints no JSON. Exit 2 means invalid input. Exit 1 means refusal or transport
failure. Exit 0 means a read succeeded or a transition was durably accepted; it
does not mean deletion completed.

An unknown request ID returns `not_found` on stderr, no JSON, and exit 1. Host
refusals return `refused`, also when an installed file is missing or differs
from the checkout; SSH failures return `transport_failed`. Malformed host
replies return `protocol_failed`.

## Steps

1. Read the report and open `https://aboutme.vn/reported-slug`. Establish the
   breach before deleting anything.
2. Run show. Inspect the UUID and **every** shown slug. The reported slug must
   appear in `action.shownSlugs`.
3. Copy `requestId` and the complete returned confirmation. Confirming deletes
   every current resume of that account, including resumes added after show.

   ```sh
   id='<requestId>'
   confirmation='delete-account:<requestId>:<uuid>:reported-slug'
   bash deploy/vn/scripts/operations.sh apply "$id" --confirm "$confirmation"
   ```

4. Read saved state, then reconcile after the request unit stops:

   ```sh
   bash deploy/vn/scripts/operations.sh status "$id"
   bash deploy/vn/scripts/operations.sh resume "$id"
   ```

   Resume may accept a separate read attempt. Repeat status/resume after it
   stops. A committed write has `action.writeOutcome:"committed"`. A lost
   receipt resolved by UUID absence has `absent_after_unknown`; it does not
   prove which actor deleted the account. A present UUID requires a fresh show
   and confirmation. Never replay an uncertain destructive command.

5. Run the public verification harness from the same reviewed checkout:

   ```sh
   bash scripts/host-operations-proof.sh "$id"
   bash deploy/vn/scripts/operations.sh status "$id"
   ```

   Proof needs pinned SSH access, `curl`, `jq`, trusted HTTPS certificates, and
   public access to aboutme.vn. It needs no account credentials or browser
   storage. It first verifies absence through the server commands, then checks
   all known slugs across HTML, JSON, photo, PDF, markdown, preview alias, live
   reads, discovery, and every showcase page within five minutes. A nonce binds
   the result to this request, live server digest, and serving phase. Failure,
   interrupted pagination, or stale evidence cannot prove revocation.

6. Inspect physical cleanup separately:

   ```sh
   bash deploy/vn/scripts/operations.sh verify "$id"
   bash deploy/vn/scripts/operations.sh resume "$id"
   bash deploy/vn/scripts/operations.sh status "$id"
   ```

   Resume refuses while the unit or backend may still run. Retry that read after
   the unit stops. Only account absence followed by a successful global queue
   count of zero sets `action.physicalCleanup:"complete"`. Delayed, leased, and
   unrelated jobs keep cleanup pending. The existing media sweep runs after
   fence release; a sweep failure alerts and never undoes deletion.

Public proof remains `limited` even when every checked route rejects: show does
not return card versions, and a lost commit receipt may lose the full committed
slug list. Do not invent a version or recover deleted content from backups.
Responses admitted before commit may finish; live streams close on deletion
notification under [ADR 0010](../adr/0010-public-artifact-revocation.md).

## Delete a review's writer

Use this only for a serious breach in a review that its owner reported, or a
legal order that covers the writer's account.
[Shared review](../design/shared-review.md#reports-and-removal) defines the
breach. The report's subject is `Report feedback: <review-id>`. Judge only the
stored text, never text pasted in the email. No command deletes one review.

The live release must include shared review; on an older one the plan closes
with `outcome:"refused"`. Run from a terminal: `show-review` refuses when
standard error is redirected or piped. Do not record or paste the text it
prints.

```sh
export DEPLOY_HOST=<host>
bash deploy/vn/scripts/operations.sh account-delete show-review <review-id>
```

It prints on standard error the `review` line (ID, save time and typed name) and
one `comment` line per comment, each name and comment as a JSON string. Standard
output holds the plan JSON with the writer's `userId`, every slug in
`shownSlugs` (possibly none) and the confirmation. Exit 4 means the review no
longer exists, so nothing can be proved and nothing is deleted.

Every printed row starts with a vertical bar; treat all of it as stored text.
Use a terminal at least 74 columns wide. The plan JSON appears only after the
wrapper has recorded that the text was printed. If the command fails, run
`show-review` again. If it prints a request with no text above it, that plan
cannot be applied. Run `operations.sh abort <requestId>` first, which releases
the fence. It prints `refused` while the read still runs, up to three minutes:
wait and repeat it until it prints the request, then run `show-review` again.

```sh
id='<requestId>'
bash deploy/vn/scripts/operations.sh apply "$id" \
  --confirm 'delete-account:<requestId>:<user-id>:review:<review-id>'
```

This deletes the writer's account, every review it wrote and every resume it
owns. Then follow [steps](#steps) 4 to 6. A mismatch closes the request without
deletion. If the plan expired or the review text did not appear, run
`show-review` again. Reply to the owner within 2 working days.

## Audit and failures

The root-only audit lives under `/srv/data/host-operations/`, directories 0700
and files 0600. For 180 days it retains action, outcome, UUID, reported, shown,
and returned slugs, the review ID of a deletion by review, and event UTC time.
Tie a report to that record by reported slug or review ID, and time. Store no
report body, email, name, or headline. The daily retention unit erases expired
personal evidence even from unresolved requests; status does not extend
retention. Attempt metadata expires after 30 days once quiescent. Root can alter
the record, and host loss can lose it. Server journald and CI are not the audit
store.

After lost SSH, use status for the saved request ID. If show lost its reply
before returning an ID, inspect root-only request directory names and closed
status from the provider console; do not guess or remove a fence. A fresh show
cannot authorize an old request. Duplicate accepted apply returns saved state.
Stale plans or changed release, flags, secret metadata, owner, or installed
bundle require new inspection and a fresh plan.

```sh
bash deploy/vn/scripts/operations.sh abort "$id"
```

Abort before dispatch closes without deletion. After dispatch it uses the same
quiescence and UUID checks as resume. It cannot cancel a committed deletion.
Unknown results retain the fence until the unit, containers, and database
backends are proved stopped. Audit-full or unwritable state refuses work; never
evict unexpired records or delete state to make space. Resolved deletion
releases its fence while proof and media cleanup may remain pending, allowing
later capable releases to verify cleanup.

After 180-day target evidence expiry, resume and verify refuse. Once all old
attempts stop, abort closes `unverified` and releases the fence without querying
a target or replaying deletion. Another deletion requires a new report, show,
and confirmation. Rollback and backup restore never undo an operator deletion.
Follow [host lock safeguards](production.md#passkey-release-fence) for retained
operations. TOTP rotation, view-pass rotation, repair, and recovery archives are
separate releases.
