# Tracks contract

The [tracks design](tracks.md) owns the product rules and decisions;
[ADR 0032](../adr/0032-private-tracks.md) records them. This page owns the
table, the owner API, its errors, the agent tools and the export shape.
`docs/api/openapi.yaml` holds the exact schemas.

## Data

Migration `00027_track_entries.sql` creates one table:

```sql
CREATE TABLE track_entries (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entry_date date NOT NULL CHECK (entry_date >= DATE '1970-01-01'),
    kind text NOT NULL CHECK (
        kind IN ('learning', 'work', 'project', 'achievement', 'note')
    ),
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    body text NOT NULL DEFAULT '' CHECK (octet_length(body) <= 8192),
    technologies text[] NOT NULL DEFAULT '{}' CHECK (
        cardinality(technologies) <= 10
    ),
    links jsonb NOT NULL DEFAULT '[]' CHECK (
        jsonb_typeof(links) = 'array' AND jsonb_array_length(links) <= 5
    ),
    project_id uuid REFERENCES projects(id) ON DELETE SET NULL,
    created_by text NOT NULL CHECK (created_by IN ('owner', 'agent')),
    updated_by text NOT NULL CHECK (updated_by IN ('owner', 'agent')),
    byte_size integer NOT NULL CHECK (byte_size BETWEEN 1 AND 16992),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX track_entries_owner_date_idx
    ON track_entries (user_id, entry_date DESC, id DESC);
CREATE INDEX track_entries_project_idx
    ON track_entries (project_id) WHERE project_id IS NOT NULL;
GRANT SELECT, INSERT, UPDATE, DELETE ON track_entries TO aboutme_app;
```

- `byte_size` is the UTF-8 length of the title, the body, each technology, and
  each link's `url` and `label`, computed in Go. Its ceiling, 16,992, is the sum
  of the field limits at four bytes a character.
- Go validates every field before a write; the checks above are the backstop.
  Element rules for `technologies` and `links` live in Go only.
- The owner index serves the list and the keyset cursor. With at most 1,000 rows
  an account, the filters scan the account's rows and need no further index. The
  partial index serves the foreign key.
- The upper date bound is a Go rule, because a check cannot read the clock. It
  is the date of the UTC time plus 14 hours, plus one day
  ([entry](tracks.md#entry)).
- The web form applies the same field rules before it sends an entry. One table,
  `apps/server/internal/track/testdata/entry_rules.json`, holds the cases, and
  both the Go test and the web test read it. The form drops blank link rows and
  the space around a value first, and its upper date is the device's tomorrow.

**Scopes.** The same migration replaces `oauth_grants_scopes_check` and
`oauth_authorization_codes_scopes_check`. Each accepts any non-empty subset of
the six scopes in canonical order, separated by single spaces:

```sql
CHECK (
    scopes <> '' AND scopes !~ ' $' AND scopes ~ (
        '^(resumes:read( |$))?(resumes:write( |$))?'
        || '(projects:read( |$))?(projects:write( |$))?'
        || '(tracks:read( |$))?(tracks:write( |$))?$'
    )
)
```

The fifteen strings migration 00019 lists all pass, and the storage parity test
generates every candidate from the six scopes. A migration between 00019 and
00027 that adds a scope must add it to this pattern, in canonical order.

**Down.** Refuse while any grant or authorization code holds `tracks:read` or
`tracks:write`, as migration 00019 does for project scopes; then restore the
00019 checks and drop the table.

**Lock order.** A tracks write takes the owner's `users` row lock that resume
and project writes take, and no other row lock. It fits the
[lock order](data.md#relational-model) unchanged.

## Owner API

Every route needs an owner session, a browser's or the
[mobile app's](mobile-auth.md#what-a-native-session-may-do), sends
`Cache-Control: no-store, no-transform`, and shares the resume read or write
limiter, as project routes do.

| Method and path              | Request                | Response                                       |
| ---------------------------- | ---------------------- | ---------------------------------------------- |
| `GET /api/v1/tracks`         | Filters, below         | `{ entries, nextCursor, total, technologies }` |
| `POST /api/v1/tracks`        | Entry content          | `201`, the entry, `ETag`, `Location`           |
| `GET /api/v1/tracks/{id}`    | None                   | The entry, `ETag`                              |
| `PUT /api/v1/tracks/{id}`    | Complete entry content | The entry, `ETag`                              |
| `DELETE /api/v1/tracks/{id}` | None                   | `{ id, deleted: true }`                        |

**Entry content** is `date`, `kind`, `title`, `body`, `technologies`, `links`
and `projectId`, under the [field rules](tracks.md#entry). `date`, `kind` and
`title` are required. `PUT` replaces the entry whole: an omitted `body` is
empty, omitted `technologies` and `links` are empty lists, and an omitted or
null `projectId` clears the link. Unknown fields, case variants and repeated
names are `400 request_invalid`, as on every route
([API conventions](api.md#conventions)).

**Entry resource** is the content plus `id`, `revision` (a decimal string),
`createdBy`, `updatedBy`, `createdAt` and `updatedAt`. Its `ETag` is
`"r<revision>"`.

**List.** Query parameters, each optional and at most once:

| Parameter    | Rule                                                           |
| ------------ | -------------------------------------------------------------- |
| `kind`       | One of the five kinds                                          |
| `technology` | 1 to 40 characters                                             |
| `projectId`  | A UUID; another account's or a missing project matches nothing |
| `from`, `to` | `YYYY-MM-DD`; `from` may not follow `to`                       |
| `q`          | 1 to 80 characters after trimming                              |
| `cursor`     | The `nextCursor` of the previous page of the same filters      |
| `limit`      | 1 to 100; default 50                                           |

Any other parameter, a repeated one or a value outside its rule is
`400 request_invalid`. Order is `entry_date DESC, id DESC`. `nextCursor` is null
on the last page; a cursor is the base64url form of the last row's date and id,
and a malformed one is `400 request_invalid`. `q` is matched with `ILIKE`
against title and body with `%`, `_` and `\` escaped. `total` counts every entry
of the account, whatever the filters. `technologies` lists the account's
distinct names ignoring case, each in the spelling of its newest entry, sorted
ignoring case, at most 200.

**Write safety.** Every write runs through the mutation chain project writes
use: an `Idempotency-Key`, `If-Match` on the entry revision for `PUT` and
`DELETE` (`POST` rejects it), the owner lock, re-authentication of the session
or token inside the transaction, and one stored replay response
([ADR 0006](../adr/0006-transactional-idempotency.md)). No tracks write needs
recent reauthentication, and none advances a resume or project revision.

Inside the transaction, under the owner lock, a create or replace:

1. validates the content;
2. checks that `projectId`, when set, names a project of the caller;
3. on create, counts the caller's entries; on both, sums `byte_size` with the
   new value in place of the old;
4. writes the row with `revision + 1` and `updated_by` from the caller.

## Errors

| Status | Code                                                   | When                                                                 |
| ------ | ------------------------------------------------------ | -------------------------------------------------------------------- |
| 400    | `request_invalid`                                      | Malformed JSON, unknown field, bad query parameter, bad id or cursor |
| 400    | `idempotency_key_required`, `idempotency_key_invalid`  | Missing or malformed key                                             |
| 400    | `precondition_malformed`, `precondition_not_supported` | Malformed `If-Match`, or `If-Match` on create                        |
| 401    | `session_required`                                     | No valid session                                                     |
| 403    | `csrf_rejected`                                        | CSRF token or exact Origin check failed                              |
| 404    | `track_entry_not_found`                                | Missing entry, or another account's                                  |
| 404    | `project_not_found`                                    | `projectId` names a missing project, or another account's            |
| 405    | `method_not_allowed`                                   | With `Allow`                                                         |
| 409    | `track_limit`                                          | The write would pass 1,000 entries or 4 MiB                          |
| 409    | `idempotency_key_reuse`                                | The key was used with a different request                            |
| 412    | `revision_mismatch`                                    | Stale `If-Match`; `details` holds the current `revision` and `entry` |
| 413    | `body_too_large`                                       | Body over 65,536 bytes                                               |
| 422    | `document_invalid`                                     | A field breaks its rule                                              |
| 428    | `precondition_required`                                | `PUT` or `DELETE` without `If-Match`                                 |
| 429    | `rate_limited`                                         | Limiter or idempotency capacity; with `Retry-After`                  |
| 500    | `internal_error`                                       | Anything else; no detail                                             |

A read of one entry and a list never answer `project_not_found`. No error
message quotes entry text.

## Capability

`GET /capabilities` carries the boolean `tracks`. It is `true` in every release
that serves these routes, and no flag or setting changes it. The web reads it,
and so does the mobile app design (`docs/design/mobile-app.md`), so that a
client never calls tracks routes a server does not have. An absent field means
no tracks.

## Agents

`/api/v1/tracks` stays session-only. Tools dispatch in process into the same
executor, as project tools do. Arguments are snake_case, `revision` is a decimal
string, every write takes `idempotency_key`, and `entry` uses the REST content
names with the same strict decoder. An entry result is the REST entry resource.

| Tool                 | Arguments                                                                             | Result                                            | Scopes         |
| -------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------- | -------------- |
| `list_track_entries` | optional `kind`, `technology`, `project_id`, `from`, `to`, `query`, `cursor`, `limit` | `entries`, `next_cursor`, `total`, `technologies` | `tracks:read`  |
| `get_track_entry`    | `entry_id`                                                                            | `entry`                                           | `tracks:read`  |
| `create_track_entry` | `idempotency_key`, `entry`                                                            | `revision`, `entry`                               | `tracks:write` |
| `update_track_entry` | `idempotency_key`, `entry_id`, `revision`, `entry`                                    | `revision`, `entry`                               | `tracks:write` |
| `delete_track_entry` | `idempotency_key`, `entry_id`, `revision`                                             | `id`, `deleted`                                   | `tracks:write` |

- A create that sets `projectId`, and an update that sets it or changes it to
  another project, also needs `projects:read`, checked before any project is
  read, so an agent without it cannot tell its own project id from another
  account's. Keeping or clearing a link needs only `tracks:write`.
- Every agent write rereads the grant inside its transaction and checks the
  complete scope set first: a grant that lacks a scope answers `scope_denied`,
  and a revoked or missing grant answers `agent_access_unavailable`.
- The closed tool error vocabulary does not grow: `track_entry_not_found` and
  `project_not_found` are `not_found`, `track_limit` is `limit_reached`,
  `revision_mismatch` is `revision_conflict`, and `document_invalid` and
  `request_invalid` are `validation_failed`.
- Tracks tool calls count against the `/mcp` limits per token and per user.
- The authorization server advertises six scopes. Its canonical order is
  `resumes:read`, `resumes:write`, `projects:read`, `projects:write`,
  `tracks:read`, `tracks:write`.
- The scopes ship in [two releases](tracks.md#release-order).

## Export

The account export's `data` gains `tracks`: every entry resource of the account
in list order, at most 1,000. They are export version 6: version 4 belongs to
assistant proposals, version 5 to their sources, and version 7, the current one,
to [shared review](shared-review-contract.md#export). The export reads tracks in
its snapshot transaction. They add 9 MiB to the export size limit in
[budgets](budgets.md), from 24 MiB to 33 MiB, before shared review adds 6 MiB.
Tracks add at most 4,194,304 bytes of text, which JSON escaping at most doubles,
and at most 1,024 bytes of structure for each of 1,000 entries, 9,412,608 bytes
in all.
