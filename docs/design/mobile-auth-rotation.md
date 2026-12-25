# Refresh token rotation

Status: Accepted (2026-12-25). The rotation and reuse rules of
[mobile sign-in](mobile-auth.md#tokens), decided by
[ADR 0034](../adr/0034-native-app-sessions.md). The
[threats page](mobile-auth-threats.md#attackers) sets the goal: a thief keeps
access only until the owner next opens the app.

## Rules

[RFC 9700 section 2.2.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-2.2.2)
requires rotation or sender constraint for public clients. Refresh tokens rotate
on every use. A phone loses responses often, so an old refresh token is treated
by what happened to its successor, as
[ADR 0015](../adr/0015-accounts-passwords-and-sessions.md) does for cookies:

| Presented refresh token                             | Result                                                                         |
| --------------------------------------------------- | ------------------------------------------------------------------------------ |
| Belongs to the current pair                         | New pair; this pair is superseded                                              |
| Superseded, and its direct successor was never used | A repeat after a lost answer. The successor is discarded and a new pair issued |
| Superseded, and its successor was used              | Reuse. The session is revoked and `401 native_session_ended` returned          |
| Discarded                                           | Reuse, as above                                                                |
| Unknown, malformed, or its session is not live      | `401 native_session_ended`                                                     |

A successor counts as used when either of its tokens is presented. Before that,
a repeat and a theft look the same, so the repeat is served, and whoever holds
the discarded pair ends the session by presenting its refresh token. Its access
token stops at once; a superseded pair's keeps its own short life.

The server therefore keeps the refresh digest of every pair until its session
ends. A retired token always names its live session and ends it, however long
ago it was replaced; the [threats page](mobile-auth-threats.md#attackers) sets
this rule. Once a session is revoked or past its absolute end, its pairs prove
nothing more, because an unknown token gets the same answer, and the daily sweep
deletes them. The access digest goes when it can open nothing: at once for a
discarded pair, at the first refresh after its expiry for a superseded one.

Each refresh adds one row. The app refreshes in the last minute of an access
token, so at most about 9,260 times in 90 days. A session holds at most 10,000
pairs, and the refresh after that ends it. A pair names the one it replaces
without a foreign key, whose action would run once for each deleted pair when an
account goes. Reuse is checked before the limit per session, so a flood of
refreshes cannot delay it.

The refresh locks the user, the session, then the pairs, and reads the clock
after the last lock, so two refreshes serialize and one that waited past the
session's end changes nothing. A first use of the successor can race a repeat of
the old token, and the pair's row lock decides: if the use commits first, the
repeat is reuse and ends the session; if the repeat commits first, the use
answers `401`.

The app follows four rules so that an honest client never looks like a thief:
one refresh runs at a time; a new pair is written to the keystore before either
token is used; a refresh without an answer is repeated with the same token; and
a late answer to a refresh already repeated is thrown away. It refreshes when
under a minute remains, and once after a `401`.
