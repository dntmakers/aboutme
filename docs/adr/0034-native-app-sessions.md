# 0034: Native app sessions

Status: Accepted (2026-12-25). Not implemented yet. The
[mobile app](../design/mobile-app.md),
[mobile sign-in](../design/mobile-auth.md) and
[mobile delivery](../design/mobile-delivery.md) designs apply it.

## Context

The product has two kinds of caller. A browser holds a `__Host-` session cookie,
fenced by CSRF and exact Origin
([ADR 0015](0015-accounts-passwords-and-sessions.md)). An assistant holds scoped
bearer tokens and cannot publish or reach the account
([ADR 0018](0018-mcp-agent-access.md)). An owner's own app on a phone is
neither: it must publish, manage devices and delete the account, and it cannot
hold a cookie safely or keep a client secret.

A phone also loses responses, is stolen, runs beside hostile apps, and suspends
the app at any moment.

## Decision

1. **A native session is an owner session.** It is a row in `sessions` with
   `client = native` and no cookie token, so its lifetimes, epoch, recent proof,
   device list and every revocation path are the existing ones. Wherever an
   accepted decision requires the owner's signed-in session, a native session
   qualifies.
2. **One first-party client, by configuration.** It is not in the assistant
   client registry, has no scopes and no stored grant.
3. **System browser, authorization code, PKCE S256.** The person signs in on the
   web pages, second factor included, and always presses Continue. A code needs
   a sign-in and factor proof within 15 minutes, lives 60 seconds, and works
   once.
4. **A claimed `https` redirect only.** This sets the minimum systems to iOS
   17.4 and Android 12.
5. **Opaque rotating tokens.** A 15-minute access token and a single-use refresh
   token, stored as SHA-256 digests. Reuse of a superseded refresh token revokes
   the session, unless its successor was never used, which means the answer was
   lost.
6. **One authentication mode per request.** On listed operations, any
   `Authorization` header selects bearer mode and the cookie is refused.
   Everywhere else a header is ignored and CSRF applies. This keeps ADR 0018's
   rule that a header never relaxes CSRF for a cookie.
7. **A closed operation list.** Sign-in methods, factors, provider links,
   export, GitHub evidence and assistant consent stay cookie-only.
8. **The server renderer stays the only one.** The app previews the server's PDF
   and embeds no web view.

## Alternatives rejected

- **Extend the assistant OAuth server with a trusted client.** Its grants,
  scopes and refusal to publish are its security boundary; a client that may
  publish and delete the account would put an exception in each check.
- **Send the session cookie from the app.** The app would hold the web's 90-day
  credential, and CSRF checks would need an exception for a client that has no
  Origin.
- **A password form in the app.** It would see the password, repeat every
  provider, passkey and recovery flow, and teach people to type passwords into
  apps.
- **A private URI scheme.** Any app can claim it or name it in its own flow, and
  PKCE does not stop a flow that the other app started.
- **Long-lived access tokens without refresh.** A copied token would work for as
  long as the session with nothing to reveal the copy.
- **Strict single-use refresh tokens.** One lost response on a mobile network
  would sign the owner out.
- **Sender-constrained tokens (DPoP).** Rotation already meets RFC 9700 for
  public clients, and proof keys would need native key code on both platforms
  and a nonce protocol. It can be added without changing the session model.
- **Signed self-contained tokens.** Revocation would wait for expiry or need the
  same database read.
- **Scopes for the app.** Every install would request all of them, so they would
  limit nothing; the operation list does.
- **A web view around the editor.** It would put the cookie, the password page
  and the editor inside the app, and stores refuse thin wrappers.

## Consequences

- Phones below iOS 17.4 and Android 12 use the web.
- Migration 00026 only adds. An older server release lists and revokes native
  sessions and never accepts one.
- The server publishes `/.well-known/apple-app-site-association` and
  `/.well-known/assetlinks.json`, which hold public identifiers. A self-hosted
  server needs its own app build to use native sign-in.
- Resume, project, history and stream handlers accept two credentials. A
  contract test calls every operation in the wrong mode.
- ADR 0018's statement that publishing stays in the web UI means the owner's own
  session, on the web or in the app. An assistant still cannot publish.
- iOS sign-in offers email and password only, because offering Google or
  LinkedIn there would require an equivalent such as Sign in with Apple. Adding
  that is a change to [ADR 0016](0016-sign-in-providers.md).
- A stolen unlocked phone can edit and publish until the owner ends its session
  from another device.

## History

- 2026-12-25: Accepted.
