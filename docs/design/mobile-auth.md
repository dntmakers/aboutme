# Mobile sign-in

Status: Accepted (2026-12-25). The contract between the
[mobile app](mobile-app.md) and the server for sign-in, sessions and tokens.
[ADR 0034](../adr/0034-native-app-sessions.md) records the decision, and
[mobile sign-in threats](mobile-auth-threats.md) traces each attacker.

The app is a first-party client. It signs in through the system browser with an
authorization code and PKCE, then holds bearer tokens for an ordinary owner
session. It is not an [assistant grant](../adr/0018-mcp-agent-access.md): it has
no scopes, no consent record and no MCP access.

## Session model

A native session is a row in `sessions`, like a browser session, with `client`
set to `native`. The row has no cookie token; its bearer tokens live in
`native_session_tokens`. Everything that already works on a session row works on
it unchanged: the 30-day idle and 90-day absolute lifetimes, the authentication
epoch, recent-proof times, the device list, revoke one or all, password reset
and change, second-factor changes, account deletion, the event stream's session
check, export and retention.

A native session is an owner session in every accepted rule that says so. It may
publish, restore and decide proposals; an assistant still may not
([ADR 0031](../adr/0031-reviewed-assistant-changes.md)).

## Client registration

There is exactly one native client, defined by configuration and code. It is not
a row in `oauth_clients`, dynamic registration cannot create it, and
`/oauth/authorize` does not know it.

| Setting                          | Value                                                                                                                        |
| -------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `NATIVE_APP_ENABLED`             | Default `false`. Off: native routes, both association files and bearer access answer `404` or `401`                          |
| `NATIVE_APP_IOS_APP_ID`          | `<team ID>.vn.aboutme.app`; blank refuses `platform=ios`                                                                     |
| `NATIVE_APP_ANDROID_CERT_SHA256` | One to 8 comma-separated signing certificate digests, as colon-separated hexadecimal bytes; blank refuses `platform=android` |
| `NATIVE_APP_MIN_BUILD_IOS`       | Default `1`; the smallest supported build number                                                                             |
| `NATIVE_APP_MIN_BUILD_ANDROID`   | Default `1`                                                                                                                  |
| `NATIVE_APP_DEV_REDIRECT`        | Default `false`; allowed only when the `PUBLIC_ORIGIN` host is `localhost` or a loopback address                             |

All are public values. Startup fails when the feature is on with neither
platform set, when a value is malformed, or when the development redirect is on
for any other origin. `client_id` is `vn.aboutme.app`; it identifies the client
and authenticates nothing, since a shipped app keeps no secret
([RFC 8252 section 8.5](https://www.rfc-editor.org/rfc/rfc8252.html#section-8.5)).

`GET /capabilities` gains `nativeApp`: `null` when off, otherwise
`{"minimumBuild": {"ios": 1, "android": 1}}`.

## Redirect

The redirect is a claimed `https` link, `<PUBLIC_ORIGIN>/oauth/native/callback`,
in production `https://aboutme.vn/oauth/native/callback`.

A private scheme such as `vn.aboutme.app:/callback` is rejected. Any app can
register it, and on iOS any app may ask the system sign-in sheet to return any
scheme to it. PKCE protects a code that another app intercepts, but not a flow
another app started: a malicious app would open this server's sign-in with its
own verifier, let the owner sign in on the genuine page, and receive a valid
code. The server could not tell it from this app.
[RFC 8252 section 7.2](https://www.rfc-editor.org/rfc/rfc8252.html#section-7.2)
recommends claimed links for this reason, and
[section 8.6](https://www.rfc-editor.org/rfc/rfc8252.html#section-8.6) requires
that identity assurance or a person's interaction before a request is granted.
This design has both.

- **iOS.** The app holds the associated domain `webcredentials:aboutme.vn`, and
  `/.well-known/apple-app-site-association` lists the app ID under
  `webcredentials`. The system sheet accepts an `https` callback only for such a
  host, from iOS 17.4.
- **Android.** The manifest claims exactly that host and path with `autoVerify`,
  and `/.well-known/assetlinks.json` lists the package and certificate digests.
  A current Chrome returns the link to the app through
  [Auth Tab](https://developer.chrome.com/docs/android/custom-tabs/guide-auth-tab)
  after the same check; another browser uses a Custom Tab and the verified link.
  From Android 12 an unverified app does not receive the link.
- Neither file claims any other path, so no public page ever opens the app. Go
  serves both as `application/json` without a redirect,
  `Cache-Control: public, max-age=3600`, and `404` while the platform is unset.
- When no app takes the link, Go answers the callback path with `400`, a plain
  text line in Vietnamese and English asking the person to open the app and sign
  in again, `no-store` and `Referrer-Policy: no-referrer`. It reads and logs no
  parameter.

Local development cannot claim a public domain. The development redirect
`vn.aboutme.app.dev:/oauth/native/callback` exists for the separately named
development build and is refused at startup for any origin but loopback. The
claimed link stays valid beside it.

## Sign-in flow

```mermaid
sequenceDiagram
  participant A as App
  participant B as System browser
  participant S as Server
  A->>A: verifier, state
  A->>B: open /authorize/app
  B->>S: read authorization (cookie)
  alt no session or no recent proof
    B->>S: normal sign-in page, second factor included
  end
  B->>B: owner presses Continue
  B->>S: approve (cookie, CSRF, Origin)
  S-->>B: redirect to the claimed link with code, state, iss
  B-->>A: the system returns the link
  A->>A: check state and iss
  A->>S: exchange code and verifier
  S-->>A: access token, refresh token
```

The app opens `/authorize/app` in the system browser, never in an embedded web
view, so it never sees a password, a factor or a cookie
([RFC 8252 section 8.12](https://www.rfc-editor.org/rfc/rfc8252.html#section-8.12)).
The browser keeps its session, so a person already signed in there only presses
Continue.

| Query parameter  | Rule                                                                                     |
| ---------------- | ---------------------------------------------------------------------------------------- |
| `client_id`      | Exactly `vn.aboutme.app`                                                                 |
| `redirect_uri`   | Exactly the redirect above                                                               |
| `response_type`  | `code`                                                                                   |
| `code_challenge` | 43 base64url characters; `code_challenge_method` is `S256`                               |
| `state`          | 43 base64url characters from 32 random bytes                                             |
| `platform`       | `ios` or `android`, and configured                                                       |
| `purpose`        | `sign_in` or `reauth`                                                                    |
| `lang`           | `vi` or `en`; sets the page language when no locale cookie exists; never sent to the API |

All nine are required. A missing, repeated, unknown or invalid parameter shows
an error page and never redirects. The page checks them first but cannot know
whether the development redirect is on, so the server's check decides. The Nuxt
page declares its path itself, because `authorize.vue` is the assistant consent
page and must not become its parent, and it stays outside the signed-in route
guard, which would send a bad link to sign-in. The page:

1. Reads `GET /auth/native/authorization`, which checks the parameters before
   the session, so a bad link never leads to sign-in. Without a session, or
   without a recent sign-in and factor proof, it goes to `/login` with itself as
   `next`.
2. Shows the account's name and email, the text "Continue to the aboutme app",
   Continue, Use another account, and Cancel. Continue is always pressed by the
   person; the page never approves by itself. Use another account signs the
   browser session out and opens `/login` with this page as `next`.
3. Sends `POST /auth/native/authorization` and follows the returned address.
   Cancel returns `error=access_denied` with `state` and `iss`; it grants
   nothing, so it needs no recent proof. An approval is only for the account on
   screen: the page reads `GET /me` before showing it and again before sending,
   and starts over when the account changed or the server answers
   `csrf_rejected`. It never repeats an approval by itself.

`/login` shows email and password only, and says that an account made with
Google or LinkedIn first adds a password on the web, when its query has
`app=ios` or a `next` that is this page with `platform=ios`. `/register` hides
provider buttons in the same case. This changes only what is shown, and keeps
the app within Apple's
[guideline 4.8](https://developer.apple.com/app-store/review/guidelines/#login-services),
which asks for an equivalent private login service when an app offers a
third-party one, and exempts an app that uses only its own accounts. Android
shows every enabled provider. Create account in the app opens the web
registration page.

The app keeps the verifier and state in memory. If the system ends the app
during sign-in, the person starts again.

## Codes

A code is 32 random bytes with the prefix `amnc_`, stored as a SHA-256 digest.
It expires in 60 seconds and binds the user, purpose, platform, challenge,
redirect, authentication epoch, proof times, and the browser session that
approved it.

The exchange locks the user, the approving session, then the code. It succeeds
when the code is unconsumed and unexpired, the client, redirect, purpose and
verifier match, the epoch is current, and the approving session has not been
revoked. The last rule makes every existing revocation cover pending codes too.
Any attempt that names a known code consumes it, whatever else is wrong.
Presenting a consumed code again revokes the session it issued.

## Tokens

| Token   | Prefix  | Life                                                                  |
| ------- | ------- | --------------------------------------------------------------------- |
| Access  | `amna_` | 15 minutes, and never past its session                                |
| Refresh | `amnr_` | One use; bounded by the session's 30-day idle and 90-day absolute end |

Both are 32 random bytes in base64url. The database holds only 32-byte SHA-256
digests, compared in constant time after an exact shape check. The prefixes
differ from assistant tokens (`amat_`, `amrt_`); `/mcp` refuses these and native
routes refuse those, before any lookup.

A bearer request is authenticated by its access digest and then by the session
row, with the same liveness and epoch rules as a cookie. A revoked session ends
at the next request, whatever its token's age. The first request with a new
access token records that the pair is in use.

### Rotation and reuse

[RFC 9700 section 2.2.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.2.2)
requires rotation or sender constraint for public clients. Refresh tokens rotate
on every use. A phone loses responses often, so an old refresh token is treated
by what happened to its successor, as
[ADR 0015](../adr/0015-accounts-passwords-and-sessions.md) does for cookies:

| Presented refresh token                                    | Result                                                                       |
| ---------------------------------------------------------- | ---------------------------------------------------------------------------- |
| Belongs to the current pair                                | New pair; this pair is superseded                                            |
| Superseded, and its direct successor was never used        | The successor is deleted and a new one issued: its delivery was never proven |
| Superseded, and its successor was used, or is itself older | Reuse. The session is revoked and `401 native_session_ended` returned        |
| Unknown, malformed, or its session is not live             | `401 native_session_ended`                                                   |

A successor counts as used when either of its tokens is presented. The refresh
locks the user, then the session, so two refreshes serialize. It updates
`last_seen_at` and deletes superseded pairs older than 7 days, at most 200 at a
time and never the presented one, whose new pair may still be lost. The
superseded pair's access token keeps its own short life.

The app follows three rules so that an honest client never looks like a thief:
one refresh runs at a time; a new pair is written to the keystore before either
token is used; and a refresh without an answer is repeated with the same token.
It refreshes when under a minute remains, and once after a `401`.

## Authentication mode

One request has one mode, chosen before any credential is read:

- **No `Authorization` header.** Cookie mode, exactly as today.
- **Any `Authorization` header, on an operation in the native list.** Bearer
  mode. The cookie is never used as a fallback. A session cookie sent beside the
  header is refused with `401`.
- **Any `Authorization` header, on any other cookie operation.** The header is
  ignored and cookie rules, CSRF included, apply. A native token therefore opens
  nothing there.

Bearer mode skips the CSRF token and the Origin check, because a browser never
attaches this credential by itself and the API offers no CORS. It keeps the
media-type, size, `If-Match` and idempotency rules. A header never relaxes CSRF
for a request that a cookie authenticates, which keeps the rule of
[ADR 0018](../adr/0018-mcp-agent-access.md).

Failures answer `401 session_required` with `WWW-Authenticate: Bearer`.
Responses in bearer mode set no cookie and no `Clear-Site-Data`. An event stream
closes when the access token that opened it expires, so no response outlives its
token; the app opens the next one with a fresh token.

`GET /me` returns `csrfToken` for a native session as its schema requires. It
matches the random secret of a row that no cookie can reach, so it is useless,
and the app ignores it.

## What a native session may do

A native session has no scopes. The person using it is the owner, and a scope
list on a first-party client would grant everything or break the app. The limit
is a closed operation list instead. An operation accepts bearer mode only when
OpenAPI lists `nativeBearer` for it. The server keeps the list by `operationId`
in one table, and tests compare it with OpenAPI: a name either side lacks fails.

| Area     | Allowed operations                                                                                                                                                                                                                                                                                                                                                                                        |
| -------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Account  | `getMe`, `deleteAccount`, `postAuthLogout`, `getSessions`, `deleteSessions`, `deleteSession`, `listAgentGrants`, `revokeAgentGrant`, `reauthNativeSession`                                                                                                                                                                                                                                                |
| Resumes  | `listResumes`, `createResume`, `getResume`, `updateResumeMetadata`, `deleteResume`, `publishResume`, `upsertResumeEntry`, `deleteResumeEntry`, `updateResumeSection`, `updateResumeStructure`, `updateResumePersonalDetails`, `downloadResumePDF`, `headResumePDF`, `uploadResumePhoto`, `getResumePhoto`, `updateResumePhotoCrop`, `deleteResumePhoto`, `linkResumeProject`, `refreshResumeProjectEntry` |
| History  | `listResumeCheckpoints`, `getResumeCheckpoint`, `restoreResumeCheckpoint`, `deleteResumeCheckpoint`, `clearResumeCheckpoints`                                                                                                                                                                                                                                                                             |
| Projects | `listProjects`, `createProject`, `getProject`, `replaceProject`, `deleteProject`                                                                                                                                                                                                                                                                                                                          |
| Tracks   | `listTrackEntries`, `createTrackEntry`, `getTrackEntry`, `replaceTrackEntry`, `deleteTrackEntry`                                                                                                                                                                                                                                                                                                          |
| Changes  | `listResumeProposals`, `acceptResumeProposal`, `rejectResumeProposal`, `listProjectProposals`, `acceptProjectProposal`, `rejectProjectProposal`                                                                                                                                                                                                                                                           |
| Reading  | `getOwnerEvents`, `listResumeViewCounts`, `getResumeViewCounts`                                                                                                                                                                                                                                                                                                                                           |

Everything else stays cookie-only: password add and change, provider linking and
unlinking, every second-factor route, account export, GitHub evidence, assistant
consent, native approval, and `updateResumeCustomization`, which the app does
not use. A stolen phone or token can therefore not change how the account is
reached, mint another credential, or approve an assistant.

## Recent sign-in and second factor

Deleting the account and releasing a public address, which includes accepting a
proposed project rename or deletion, need a sign-in within 15 minutes and, for
an enrolled account, a factor proof in the same window. The server applies the
same check to the native session row and answers `403 reauth_required`.

The app then opens `/authorize/app` with `purpose=reauth`. The browser signs in
again if its own proof is older than the window, second factor included. The app
sends the code to `POST /auth/native/reauth` with its bearer token. The server
copies the browser session's proof times to the native session when the code
belongs to the same user, and answers `204`. A code for another account answers
`400 native_code_invalid` and changes nothing. The app repeats the refused
request only after the person confirms it again.

A new native session starts with the proof times of the browser session that
approved it.

## Devices, sign-out and deletion

- `SessionDevice` gains `client`, `browser` or `native`. The web and the app
  name a native row "aboutme app" with its platform, from the recorded
  `User-Agent`.
- An account has at most 10 live native sessions. An eleventh sign-in revokes
  the one seen least recently, in the exchange transaction.
- Sign out calls `POST /auth/logout`, then deletes the tokens and local data
  whatever the answer. The browser may still be signed in; the app says so and
  links the device list.
- Ending the app's own session from its device list signs the app out.
- Account deletion uses `DELETE /me`. It revokes every session and deletes codes
  and tokens with the account; the app then removes its local data and shows the
  existing deletion copy. Both stores require deletion
  [inside](https://developer.apple.com/support/offering-account-deletion-in-your-app/)
  the app, and Google Play also requires a
  [web address](https://support.google.com/googleplay/android-developer/answer/13327111)
  for it, `https://aboutme.vn/app/settings/sessions`.

## HTTP contract

Paths are under `/api/v1`. Bodies are strict JSON, at most 4 KiB. Every response
is `no-store, no-transform`.

| Operation                                                      | Authentication       | Request                                                                                                                                            | Success                                     |
| -------------------------------------------------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------- |
| `GET /auth/native/authorization`, `getNativeAuthorization`     | Cookie               | The query above, without `lang`                                                                                                                    | `200` `{platform, purpose, reauthRequired}` |
| `POST /auth/native/authorization`, `decideNativeAuthorization` | Cookie, CSRF, Origin | `{clientId, redirectUri, responseType, codeChallenge, codeChallengeMethod, state, platform, purpose, decision}`; `decision` is `approve` or `deny` | `200` `{redirectTo}`                        |
| `POST /auth/native/token`, `exchangeNativeCode`                | None                 | `{clientId, code, codeVerifier, redirectUri}`                                                                                                      | `200` `NativeTokens`                        |
| `POST /auth/native/refresh`, `refreshNativeSession`            | None                 | `{clientId, refreshToken}`                                                                                                                         | `200` `NativeTokens`                        |
| `POST /auth/native/reauth`, `reauthNativeSession`              | `nativeBearer`       | `{clientId, code, codeVerifier, redirectUri}`                                                                                                      | `204`                                       |

`NativeTokens` is
`{accessToken, accessExpiresAt, refreshToken, sessionId, userId, sessionExpiresAt}`;
`sessionExpiresAt` is the absolute end. The two unauthenticated operations parse
no cookie and set none. `redirectTo` carries `code`, `state` and `iss`; the app
rejects an answer whose `state` or `iss` differs.

OpenAPI adds the security scheme `nativeBearer`, type `http`, scheme `bearer`.
Each allowed operation lists it as an alternative to its cookie requirement.

| Status             | Code                     | When                                                                       |
| ------------------ | ------------------------ | -------------------------------------------------------------------------- |
| 400                | `native_request_invalid` | A parameter or body field is missing, unknown or malformed                 |
| 400                | `native_code_invalid`    | Any failed exchange or reauth code, without saying why                     |
| 401                | `native_session_ended`   | A refresh that cannot continue; the app returns to sign-in                 |
| 401                | `session_required`       | No live session for the request, in either mode                            |
| 403                | `csrf_rejected`          | Approval without a valid CSRF token or Origin                              |
| 403                | `reauth_required`        | Approval or a sensitive operation without recent proof                     |
| 404                | `not_found`              | The feature or platform is off                                             |
| 413, 415, 429, 503 | Existing codes           | Body size, media type, rate limit with `Retry-After`, database unavailable |

## Limits

[Numeric budgets](budgets.md#native-app-sessions) holds the values. Exchange,
refresh and reauth share an admission limit per address, sized for mobile
carriers that put many people behind one, and refresh has a second limit per
session. Approval uses the existing privileged sign-in limit. Resume, project
and stream limits apply per account and address as for the web.

## Storage

Migration 00026 only adds, so it raises no schema floor
([ADR 0005](../adr/0005-database-migrations.md)):

- `sessions.client`, text, not null, default `browser`, `browser` or `native`.
- `sessions.token_hash` becomes nullable, with a check: a browser row has one; a
  native row has none, and no `rotated_from` or `rotation_grace_until`.
- `native_session_tokens`: `id`, `session_id` (cascade), `access_digest` and
  `refresh_digest` (32 bytes, each unique), `created_at`, `access_expires_at`,
  `used_at`, `superseded_at`, `replaces` (self reference, set null). A partial
  unique index allows one current pair per session.
- `native_authorization_codes`: `code_digest` (32 bytes, primary key), `user_id`
  and `approved_by` session (cascade), `purpose`, `platform`, `code_challenge`,
  `redirect_uri`, `auth_epoch`, `reauthenticated_at`,
  `second_factor_verified_at`, `created_at`, `expires_at`, `consumed_at`,
  `issued_session_id` (cascade).

Every foreign key has an index, and the application role gets row access only.
An approval deletes at most 200 codes that expired over a day ago, and the daily
session sweep deletes the rest with their sessions. The account export lists no
sessions, so it holds nothing of a native one.

A server release from before this migration runs against it: it lists and
revokes native rows, never authenticates one, and rolling back signs no browser
out. The down migration deletes native sessions first. Losing the two new tables
signs app users out and loses nothing else.

## Tests

- **Store:** each check constraint, one current pair, cascade on session and
  account deletion, up and down with native rows present.
- **Exchange:** every binding wrong in turn, expiry, a second use, an approving
  session revoked between approval and exchange, an epoch change between them,
  and the eleventh session.
- **Rotation:** each row of the table, two concurrent refreshes, a lost response
  repeated three times, and a stolen token used first by either side.
- **Mode:** every operation in OpenAPI called with a valid native token and no
  cookie: allowed ones work, all others answer as for no session. Header with
  cookie is refused, a malformed header never falls back, and every existing
  CSRF test passes unchanged.
- **Separation:** native tokens at `/mcp` and `/oauth/*`, assistant tokens at
  native operations.
- **Revocation:** log out everywhere, password reset and change, factor change
  and account deletion each end a native session, its stream and its pending
  code.
- **Browser proof:** sign-in, second factor, cancel, use another account,
  invalid parameters without a redirect, and the iOS login variant, in both
  languages.
