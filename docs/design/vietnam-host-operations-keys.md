# Vietnam host key operations

This page holds the secret custody and key rotation contracts of the
[host operations](vietnam-host-operations.md) design.

## Secret custody and maintenance

Keys are generated on-host as 32 random bytes encoded in canonical 43-character
base64url. Root owns `/etc/aboutme/secrets/` (0700), active files (0400),
`staging/<id>/` (0700), and `archive/<derived-id>` (0400). Only root may read
staging or archives. They are never directory-mounted into containers, included
by generic Podman sync, or passed to the application before activation. Reject
symlinks and unsafe modes before reads/writes. A request adopts its existing
staged key after a crash; it never generates a second key for the same intent.

Inject selected named Podman `type=env` secrets from files/stdin. Secret values
must never appear in command arguments, unit Environment lines, exported shell
variables, traces, diagnostics, environment dumps, journal, or core dumps. They
necessarily exist in the receiving process environment and memory; that process
and host root can read them. Disable core dumps for the runner and its
containers. Containers use no host PID namespace, privilege, Podman socket,
archive mount, or broad host mount; drop capabilities, set no-new-privileges,
read-only rootfs, 256 MiB memory and equal memory-swap limit, and no restart.
Only the socket and bounded tmpfs are mounted. Use `--log-driver=none` and
capture stdout privately before validation. Do not reuse job-run.sh wholesale.

Before activation, encrypt a stable snapshot of rotation keys and their staging
and archives in the closed
[recovery archive](vietnam-host-operations-recovery.md#recovery-archive) format
on-host to the configured age recipient. The identity stays off-host. New
`secrets-host.sh operation-copy <id>` takes no caller-selected recipient/path;
it emits only ciphertext. Root-owned 0600 `/etc/aboutme/operations.json` pins
the recipient as the sole `ageRecipient` field, copied from
`host/env/operations.json.example` only when missing. No identity is stored
there. The wrapper uses the owner's configured `ABOUTME_INFRA_DIR` outside the
checkout; no remote output path is accepted. The wrapper saves it to the owner's
configured `aboutme-infra` directory, mode 0600, fsyncs file and directory, and
sends `recovery-copy <id> <sha256>` to the runner. Hash the exported ciphertext,
not plaintext. The receipt must match the saved export hash and staged key ID.
Lost replies reuse that same export; export failure or missing receipt blocks
activation. Only an authenticated operator can attest off-host durability.

Before changing an active file, Podman secret, or flags, write
`/srv/data/host-operations/key-change.json` with request ID, saved release, and
stage. Fence checks reject every serving, migration, and job start while it
exists, including after reboot or if malformed. Missing data mounts fail these
checks closed. Maintenance and the units it depends on may start
([decided rules](#maintenance-and-restart)). Only the owning runner may render
saved units under the marker; it may not start them. Generic secret
import/replacement and sync for these keys refuse outside this protocol, except
missing-key bootstrap before any serving release exists.

Stop timers, drain jobs, acquire the workload lock, start maintenance, stop
serving Caddy and Go, and prove units, containers, and their DB backends
stopped. Require an external marked 503 before active writes. Staging and
recovery export precede maintenance. New `deploy-host.sh <id> <tag> reload-live`
reconciles the saved digests, flags and secret metadata without migration,
backup, observer change, or nested deploy.sh. It renders under the owner
checkpoint, fsyncs `starting`, removes the marker only after all
files/secrets/units agree, then starts web/Go/Caddy and checks local readiness.
Finish by stopping maintenance, restoring timers and proving serving externally.
Failed starts retain the fence and maintenance; ordinary resume uses the same
keys and release, never old secrets. An incompatible image or defective runner
uses quiescent repair, without requiring successful startup or safe suspension.

Release the workload lock while awaiting a proof or ten-minute wait, retaining
the fence. Reacquire and revalidate before effects. The key marker blocks starts
only while configuration is inconsistent; a retained rotation lock alone must
allow the reconciled release to serve for sign-in proofs and owner recovery.
Protect key file changes and exports with that same protocol so a concurrent
import cannot invalidate a receipt. Backups retain their existing timers.

## TOTP rotation and recovery

[TOTP key management](totp-key-management.md) owns cryptography and batching. A
plan requires no previous slot and zero off-active rows, including expired
enrollments. Apply rechecks this, chooses the other slot, archives its retired
contents before reuse, stages the new key, and obtains the recovery receipt. The
`prepared` proof enrolls a temporary factor under the old active key and proves
sign-in before switching. Missing proof inputs block before maintenance.

Under maintenance, install the staged key in the other slot, sync that named
Podman secret, atomically set new active/old previous in flags, and reload.
Persist switch boot ID and monotonic time after the new configuration is active;
uncertain timing restarts the ten-minute wait. Users see maintenance 503 during
the switch; afterwards existing codes work through either ring entry. Factor
secrets, recovery codes, sessions, and authentication epochs are not changed by
re-encryption. Normal concurrent enrollments and lazy rotation use active.

Run existing `totp-key-reencrypt`: at most 200 rows per batch, 10,000 rows and
30 minutes per run. Limit reached, skipped rows, or decrypt failure can leave
work. Retain both keys. A failed run's counts prove nothing; `resume` explicitly
runs the next bounded pass. Unknown effects first require quiescence. Two
successful status snapshots must report zero off-active rows, with the second at
least ten monotonic minutes after switch; a reboot restarts that wait. Require
the `serving` sign-in proof before retirement.

`retire` takes locks, rechecks zero, archives the previous key, obtains a fresh
recovery-copy receipt including the archive, then uses maintenance to remove
only the previous-slot mapping and reload. Remove that slot's Podman secret only
after old containers stop. Require the `retired` proof. Do not infer zero from a
failed query, health check, skip count, or elapsed enrollment lifetime.

| Interrupted point       | `resume` / `abort` behavior                                                                                                                                                             |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Before active writes    | Resume same staging/proof; abort discards staging and restores saved serving/timers if stopped. Retained ciphertext remains encrypted.                                                  |
| During switch or reload | Reconcile forward to staged active plus old previous. Abort is refused until that ring serves safely. Never return to the old-only ring.                                                |
| During re-encryption    | Prove stopped, retain both keys, continue bounded batches on resume. Abort may close as `suspended` after ring/readiness checks; it releases the fence but keeps request and both keys. |
| Suspended               | Owner can repair a failing factor through passkey/recovery. Resume reacquires the fence; drift refuses until `rebind` adopts it. A new rotation is refused until this request retires.  |
| During retirement       | Reconcile new active and archived previous, repeat zero/readiness/proof checks. Never discard either file on an uncertain result.                                                       |
| Completed               | Resume/retire return saved outcome without writes; verify may repeat reads.                                                                                                             |

A suspended request holds no fence, so normal work continues: an image fix, a
deployed flag change, a replaced database secret. A normal deploy must preserve
both ring mappings and derived IDs and meet all floors. Automatic resume refuses
drift of the release, flags or database secret. `rebind` requires exact
`resume-totp:<id>:<new-tag>:<active-key-id>:<previous-key-id>` confirmation,
fresh eligibility/provenance and installed-hash checks, and a healthy live
release in the wrapper's tested rotation-contract allowlist. Under locks, prove
old attempts stopped, the ring mappings and key secret IDs match the saved ones
and the [flags preflight](#flags-preflight) passes. Atomically save the current
release record, flags hash and database secret ID, invalidate proof nonces and
zero snapshots, and restart the ten-minute wait; `<new-tag>` is the live tag
even when the release did not change. No key, flag, floor or row changes.
Duplicate identical rebind succeeds; ring or key drift refuses. Resume then runs
the same bounded re-encryption and fresh proofs. An image with an incompatible
command contract needs a forward fix that preserves this contract before rebind.
A decrypt failure leaves the row unavailable with
`503 authentication_unavailable`; passkeys, recovery, and `/readyz` continue.
Only the account owner can replace/remove the factor. Never reset credentials as
an operator ([ADR 0017](../adr/0017-second-factor-authentication.md)).

Keep derived-ID archives and encrypted copies for every dependent backup/WAL
restore target, at least 30 days. These releases do not implement key pruning;
retain archives until a reviewed inventory-based disposal procedure exists.
Restore follows the recovery archive's ring selection and validation rules,
including staged keys after partial activation, with at most two in runtime.
Unknown IDs or unavailable keys block TOTP recovery, never authorize rewriting
factors. A DB restore never restores the release floor or authorizes an older
image.

## View-pass rotation and recovery

Stage a key, recovery receipt and `prepared` old-pass witness as for TOTP. Under
maintenance persist intent, replace `view-pass-key` atomically, replace its
named Podman secret, and recreate the saved release. Go loads the key at
startup; replacing a Podman secret alone does not update a running process.
Resume reconciles to that staged key. Before replacement abort may discard it;
after replacement abort can only finish safe serving with the new key and record
`unverified`. Never restore the old key, including during image rollback or DB
restore. Preserve resume epochs, publish state, flags, and release floor.

Every viewer must sign in again. Account sessions are unaffected. Verify the
same unexpired old pass rejects every protected route while a fresh pass admits
those routes for the same resume ID and epoch, as specified in
[proofs](vietnam-host-operations-proofs.md). An expired/lost witness or changed
epoch is inconclusive: restore readiness, close `unverified`, then make a new
plan/witness and rotate again. Do not claim revocation proof. Recovery manifests
mark every exported view key retired for restore; restore always generates a
fresh view key instead of loading any historical copy.

## Decided execution rules

These rules settle points the contracts above leave open. Each gives its reason.

### Admission

- Rotation needs live release v0.10.9 (numeric 10009) or later, the first tag
  that carries the rotation commands. `OPERATION_ROTATION_FLOOR` in
  `host/operation-state.sh` holds the number; the wrapper, the host, repair and
  the proof wrapper check it before they write state. That release and every
  later one form the rotation contract allowlist; a later incompatible command
  must raise the number.
- `plan` refuses while any rotation of either kind is unresolved or suspended.
  Two rotations would share one flags file, one marker, and one fence.
- `plan` refuses without `age` or a valid `ageRecipient`, so a missing recipient
  stops the work before a key exists.
- `plan` refuses while any operation owns the fence, before it writes a record.
  If the request cannot start its unit, it closes the record `refused` at once.
  A record left in `planning` past its deadline no longer blocks a new plan, and
  the retention timer closes it. The operator never saw its ID, so it must not
  wait for one.
- `apply` takes the fence, checks the live release, flags, and secret metadata
  again, and only then saves `accepted`. An accepted rotation therefore always
  owns the fence, and no deploy can change the host under it. Resuming a
  suspended request follows the same order.
- `verify` on an open rotation issues a fresh challenge when a proof is due and
  otherwise refuses. On a closed request it returns saved state. A `proof` only
  records its result; `resume` or `retire` consumes it. One verb therefore owns
  each effect.
- The wrapper downloads and acknowledges a recovery copy on `resume` and
  `retire`, then repeats that verb. `status` never exports, because it must not
  change state.

### Flags preflight

A rotation starts only from flags the app has served. Each successful `app-up`
records the SHA-256 of `flags.env` in `/var/lib/aboutme/flags.served.sha256`
while the file still matches the last render; otherwise it removes the record,
and `plan` refuses until a deploy. `plan`, `apply` and the resume of a suspended
rotation require the current file to match that record and to pass the
deployer's `secrets-check` for the running release. An edited but undeployed
value, including one only the server validates, is therefore refused while the
app still serves. After such a refusal, deploy the current release again, which
also writes the first record on a host that has none.

The preflight also renders both slot lines for every ring a rotation can write
and compares the result with the file. It refuses when any other line would
change, so the switch cannot meet a file it would damage. The writer adds a
missing final newline before it appends a slot line.

After acceptance the saved flags hash binds the file, and only the rotation's
own slot lines change. Recovery never needs a flags edit: if someone changes the
file during maintenance, restore the saved content and `resume`. A suspended
request is the exception: `rebind` adopts a deployed change. If a repair
installs a release or deployer that refuses a value the old one served, the way
forward is another quiescent repair, not a flags edit.

### Maintenance and restart

- Both TOTP maintenance windows need their own external 503 proof. The proof of
  the first window says nothing about the second.
- If the host reboots or serves again after quiescence, `resume` stops it again
  and asks for a new maintenance proof. This also holds at the saved `switching`
  step before the marker exists: the earlier proof is cleared, because users
  were served after it.
- `reload-live` runs only at the saved `starting` step with a matching marker.
  Re-entry to that step writes the marker again before any unit changes, so a
  crash after the marker cleared cannot leave a half-rendered start unguarded.
- While the marker exists the fence admits only `aboutme-maintenance`, the
  PostgreSQL cluster, `aboutme-crowdsec-retention-startup`,
  `aboutme-crowdsec-retention`, `crowdsec`, and `crowdsec-firewall-bouncer`. The
  maintenance edge requires the startup gate. A refused retention pass, which
  runs every five minutes and can restart CrowdSec and its bouncer, stops every
  edge and denies later starts, so recovery could never bring maintenance back.
  These units read only the CrowdSec database and its own credentials, never a
  rotation key, and none of them serves the app. A retention pass restarts only
  edges that were active, and serving Caddy has its own fence check.
  `aboutme-crowdsec-vacuum` stays blocked; its failure only sends an alert.
- `aboutme-caddy` has unit conditions that skip its start while the marker
  exists. A refused `ExecStartPre` would make systemd retry it every five
  seconds, and an edge between states makes the retention pass fail closed.
  `plan` refuses until a deploy has rendered a unit with this condition.
- `aboutme-caddy` carries the same conditions for the
  [database-change marker](deployment.md#database-change-marker). While that one
  exists, `fence.sh lock-for` refuses new requests.
- After a reboot under the marker nothing serves, not even the 503 page, until
  `resume` or `repair` starts maintenance. Only the owning request may decide
  that the host is safe to answer.
- Generic `podman-sync` and `generate` skip the three rotation keys once a
  release record exists, instead of failing. The other secrets still need them.
  Import and replacement of those keys refuse.
- `view-pass-key` is never imported, even before the first release, and
  `age-copy` leaves out that key and all staging. A copy taken before a rotation
  would otherwise bring an ended key back on a rebuilt host. `generate` makes a
  fresh one there. The archive of retired TOTP keys stays in the copy, because a
  database restore can need them.

### Evidence

- A later nonzero snapshot clears both zero results and the serving proof and
  returns to re-encryption. The older evidence no longer describes the rows. In
  the retirement window this happens while the app still serves: maintenance
  stops, the timers start again, and retirement later takes a new export and a
  new maintenance proof.
- A replaced view key is not archived on the host. No recovery path may load it;
  the encrypted export keeps the retired copy the archive format requires.
- Re-encryption failures keep at most 100 row IDs and the full count. The host
  removes them 30 days after the failed run. Audit events and attempts of a
  rotation also expire after 30 days. The compact request record stays: it holds
  no personal data or key, and a late duplicate command needs its outcome.
- The runner bounds container output with a pipe, not a file size limit. A file
  size limit also applies to Podman's own state files and can stop Podman.

### Abort and closure

| Saved point                                  | `abort` result                                                     |
| -------------------------------------------- | ------------------------------------------------------------------ |
| Before active writes, switch window          | Discards staging, restores serving and timers, closes `aborted`.   |
| TOTP active writes until the ring serves     | Refuses; `resume` finishes the switch.                             |
| TOTP `serving` through `archived`            | Closes `suspended` with both keys after ring and readiness checks. |
| TOTP retirement window, before its writes    | Restores serving and closes `suspended`.                           |
| TOTP retirement after its writes             | Refuses; `resume` finishes the retirement.                         |
| View-pass replacement started                | Finishes safe serving with the new key and closes `unverified`.    |
| View-pass `serving` with no accepted witness | Closes `unverified`.                                               |

- An abort before active writes compares nothing with the saved release, flags,
  or secret metadata. No key changed, so a drifted host must not trap the fence.
  It needs only that the marker is absent and that the app serves again.
- `resume` refuses before active writes when the staged key is missing or has
  another ID, and changes nothing. `abort` still works.
- Closure saves the outcome first and discards staging only afterwards, before
  the fence release. A failed save therefore leaves staging for the next
  `resume` or `abort`, and an interrupted discard is repeated.
- A unit that closes a request keeps the fence until the next `resume` or
  `abort` proves the unit stopped and releases it. A unit cannot prove its own
  exit.
- Closure saves its outcome before it releases the fence. A later `resume` or
  `abort` finishes an interrupted release only when that request still owns the
  fence.
- Resuming a suspended request repeats a bounded re-encryption pass and both
  zero snapshots. It keeps the switch time on the same boot, because the ring
  did not change. `rebind` always restarts the wait.
- `rebind` runs under the request lock with the fence proved free, and saves the
  new binding in one write. It changes nothing outside the request record, so it
  needs no unit.
- Exports stay in the request's staging directory, outside the 64 MiB request
  quota. A crashed export is adopted by its saved hash, and closure removes it.
  Retirement deletes an older retirement export first, because its ring and
  archive contents may be stale.
