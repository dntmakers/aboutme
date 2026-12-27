# Vietnam host operations recovery

This page holds the quiescent repair and recovery archive contracts of the
[host operations](vietnam-host-operations.md) design and its
[delivery companion](vietnam-host-operations-delivery.md).

## Quiescent repair

This is a privileged host procedure for a rotation that cannot serve, not a new
public command or ordinary `rebind`. It ships with TOTP rotation and applies to
view-pass rotation when that feature ships. The operator runs a reviewed repair
bundle from clean, current reviewed `main` over pinned SSH as `aboutme-admin`
with sudo, independently of every installed helper. The repair replaces the
files in the [operation file list](#one-file-list) and can bind a compatible
forward image. It must support the saved version-1 protocol and existing
database schema; no migration, DB restore, key generation, credential reset, or
general installer runs here.

1. Verify the repair bundle's exact hashes, independent review and green CI;
   verify any image's normal tag eligibility, provenance and amd64 digests. The
   image must meet every current floor and enabled flag, and the tested rotation
   contract allowlist. No healthy live release or successful suspension is an
   entry condition. Unknown/malformed state requires a separately reviewed
   recovery; this path never guesses a missing key or marker owner.
2. Stop the old request unit before taking its flock; never treat stop success
   as quiescence. Take the request flock and fence as its same owner, drain
   jobs, then take the workload lock. Stop serving units and all matching
   containers; prove all matching operation and serving DB backends absent. Keep
   timers stopped and prove external maintenance 503. Take a root-only
   checkpoint of request state, fence, marker, flags and key metadata. Preserve
   key bytes, staging, archives and recovery receipts in place, without emitting
   values. Pass every [check](#checks-before-the-marker). Retain the key marker,
   or create one for this request before code or binding changes. Keep it
   through repair; ordinary starts and installation stay blocked.
3. Fsync a repair intent in the request with old/new release records, bundle
   hashes, reason, UTC and stage (`installing|bound|verified`). Retain attempt
   history, target rotation, fence owner, markers, flags and release floors.
   Install only the reviewed files while quiescent; until every installed hash
   matches, run only the bundle's verified copies. Interrupted installation
   stays fenced.
4. If the image changes, reconcile the request, fence tag and existing marker's
   release binding to the new record under that intent. Partial binding blocks
   every start; recovery uses the intent to finish the same binding, never clear
   ownership. Keep the old record as evidence. Invalidate proof nonces and zero
   snapshots and restart the TOTP wait. A bundle-only repair keeps the image.
5. The repaired owning runner resumes the saved rotation forward with the same
   keys and target ring. Only its normal file/secret/unit consistency checks may
   remove a key marker. Then use `reload-live` and fresh readiness, ring and
   external serving checks. No repair step bypasses a marker to start an image.

The operator records `verified` only after installed hashes and running digests
match the repair intent, configuration matches the intended ring/key, and fresh
action-specific serving proof passes (or view-pass closes `unverified` under its
lost-witness rule). TOTP re-encryption, zero snapshots, wait and retirement
still finish through normal resume/retire. Repair success never implies rotation
completion. Failure retains maintenance and the fence; a retry adopts the same
intent after quiescence. No automatic rollback, fence clear or state deletion.

## Recovery archive

TOTP rotation ships this versioned format; deletion needs no archive or age
recipient. `operation-copy` normalizes only TOTP and view keys from current
files, staging and archives into an age-encrypted, uncompressed tar. Plaintext
contains exactly `manifest.json` and the regular files it lists, no host paths,
other credentials, database, request audit or identity. Key files contain
exactly 43 ASCII base64url bytes without a newline. Directories are implicit.
Limit the manifest to 1 MiB, keys to 4096 entries, and decrypted tar to 8 MiB;
refuse export overflow without pruning keys. Manifest JSON has exactly these
required fields:

| Field                       | Contract                                                                                                                                             |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `schemaVersion`             | Integer 1. Unknown versions refuse restore.                                                                                                          |
| `requestId`, `kind`         | Existing request grammar; kind is `totp-rotate` or `view-pass-rotate`.                                                                               |
| `createdAt`, `purpose`      | UTC RFC3339; `switch` or `retire` (TOTP only).                                                                                                       |
| `release`, `minimumRelease` | Closed saved release-json; nonnegative integer host floor at export.                                                                                 |
| `totpBefore`, `totpAfter`   | Each exactly `{active,previous}`; active is `{slot,keyId}`, previous is that shape or null. Slot is `a` or `b`; ID uses the TOTP derived-ID grammar. |
| `viewKeys`                  | Array of exactly `{sha256,restoreState}`; state is always `retired`. Includes current, staged and archived view keys.                                |
| `files`                     | Array of exactly `{path,sha256}`; digests are 64 lowercase hex over the normalized file bytes.                                                       |

TOTP paths are exactly `keys/totp/<derived-id>`; view paths are exactly
`keys/view/<sha256>`. Sort files by path and `viewKeys` by digest; reject
duplicates. Every ring/view reference must name a file; every view file needs a
`viewKeys` entry. Unreferenced TOTP files are historical keys, never implicit
active slots. For a TOTP switch, `totpBefore` is the saved old-only ring and
`totpAfter` is staged active plus old previous. For retirement, before is the
two-key ring and after removes previous. View rotation keeps both TOTP ring
records identical. Slot and ID must be distinct within a ring; the union
contains at most two TOTP IDs, each mapped to the same slot across both rings.
The manifest describes intent, not proof of activation. `restoreState:retired`
forbids loading any exported view key on restore, even if still live or staged
when exported. Activation itself continues to use the original request state.
Export validates this contract against the saved request, release and staged key
ID before encryption. Every `sha256` field uses 64 lowercase hex characters.

Restore is an operator-run, reviewed host recovery under maintenance. Decrypt
through a process using the separately held age identity, never through model
context, logs or the repository. Use a fresh root-only destination and validate
the complete archive before installing anything: age authentication, closed JSON
without unknown or duplicate fields, sizes, canonical encoding, digests, derived
TOTP IDs, ring transitions and exact file set. Reject links, special files,
absolute/traversal paths, duplicate tar entries and unlisted/trailing content;
never extract over live files. Restore modes are directories 0700, keys 0400.

Inventory distinct key IDs from **all** restored TOTP credential and enrollment
rows, including expired enrollments, without printing row data. Select a
retained manifest whose before/after union covers that inventory; timestamps and
current slot filenames never establish precedence. Install `totpAfter.active`,
including its staged bytes when activation was partial, and map the union's
other key as previous in its recorded slot. This deliberately retains both keys
even for a retirement export. A pre-switch DB can also move forward through this
ring. More than two row IDs, missing keys or no matching manifest stops
recovery; historical TOTP files require their matching retained manifest, not a
guessed mapping. Do not merge conflicting manifests or rewrite factors to make
them fit.

Generate a fresh view key on the restored host; every historical view key stays
retired. The manifest never overwrites surviving request state, markers, flags
or floors, and never authorizes replay of an interrupted request. Resolve those
under the reviewed recovery before serving. Use an eligible schema-compatible
image at or above the current host floor, manifest floor and all enabled-flag
floors; loss of current floor authority requires reviewed reconstruction before
serving, not adoption of the archived floor. Start a fresh ten-minute wait when
the restored ring becomes active; reboot restarts it. Prove normal
re-encryption, both zero snapshots and TOTP sign-in before retiring the previous
key. Require readiness and external serving proofs; retain both keys on failure.

## One file list

`operation_files` in `host/operation-repair.sh` names every installed file that
an operation runs or renders. The wrapper compares the hash of each with the
checkout before it sends a request, and a repair carries and installs each at
the path the same list gives. The list is complete rather than optional: a
repair that left out one changed file would leave a rotation that the wrapper
refuses to resume and the installer refuses to replace.
`deploy/vn/tests/host-operations-test.sh` fails when an operation file is
missing from the list, when the wrapper and the repair differ, or when
`install.sh` does not install a listed file.

## Checks before the marker

A marker blocks every start and every abort, so `apply` refuses first when
anything it needs is wrong. It checks before it stops a job, and again once the
app is stopped, because a serving app can still store a newer document version.
Each refusal prints one line with the reason.

| Check                                                                     | Applies                     |
| ------------------------------------------------------------------------- | --------------------------- |
| The plan, the new release record and the saved intent are valid           | Always                      |
| The release meets every floor and is not older than the saved one         | Always                      |
| All four images are on the host for `linux/amd64`                         | Always                      |
| The [database check](deployment.md#database-check) with the rollback rule | A new release               |
| Release record, flags, database secret and staged key match the request   | Only while no marker exists |
| The new deployer's `secrets-check` passes                                 | Only while no marker exists |

A repair that keeps the image skips the database check: that release served this
database, and no migration can run while the rotation owns the fence. The last
two rows need a complete key ring, which an interrupted switch may not have; its
marker already exists, and `resume` finishes the ring after the repair.

The deployer's [database-change marker](deployment.md#database-change-marker)
cannot exist during a rotation or repair. Only the owner of the fence writes it,
and a rotation owns the fence until it closes. A repair binds only a release
whose migrations are all applied, so it never needs to set that marker.

## Decided repair and restore rules

- `operation-repair.sh apply <id> <bundle-directory>` accepts only the
  `quiescing`, `quiesced`, `switching`, and `starting` steps. Earlier and later
  steps serve and use ordinary resume, abort, or `rebind`.
- The bundle is a flat, root-owned 0700 directory that
  `scripts/repair-bundle.sh` writes from the reviewed checkout. Its
  `repair.json` holds exactly `{files, reason, release}`: every listed file name
  with its SHA-256 digest, a reason of at most 200 characters, and null to keep
  the image or `release_tag`, the three pinned images, and the `migrations` and
  `documents` the tagged commit knows. The host derives the release number and
  keeps the maintenance image, so no one writes a release record by hand.
- Every program that `apply` runs comes from the bundle. An installed file is
  only replaced. When maintenance is down and the installed fence helper cannot
  admit it, `apply` proves the app stopped, installs the files, and starts
  maintenance afterwards.
- `apply` is the only entry. The step that runs under the workload lock is not a
  command, and it checks the plan, bundle hashes, saved step, and fence owner
  again. The new release number must be at least the saved one, because an older
  image can lack support for the state the rotation already wrote.
- After the checks the helper saves the intent, installs the files, checks their
  hashes, starts maintenance, and binds the image.
- `fence.sh rebind-for <kind> <old-tag> <new-tag> <id>` changes only the bound
  tag of the same owner while the marker exists. It accepts the old or the new
  tag, so an interrupted binding can finish. It never lowers the floor.
- Repair returns the request to `quiesced` and requires a new maintenance proof.
  It counts as an active write, so abort cannot discard the staged key.
- The installed release record stays until `reload-live` replaces it. It is the
  intent's old record.
- `operation-repair.sh verify <id>` records `verified` only after the installed
  hashes, live digests, ring, and the serving or retirement proof match. A
  view-pass rotation must close first.
- Pull a new image before repair. Repair has no network step.
- `operation-archive.sh unpack <empty-directory>` accepts an archive only when
  repacking its validated contents gives the same bytes. This rejects trailing
  data, links, odd headers and reordered entries with one rule. It writes TOTP
  keys and the manifest, never a view key.
- `operation-archive.sh ring <directory>` reads the distinct key IDs of all
  restored rows from stdin and prints the slots to install. It refuses an ID
  outside the manifest's union.
