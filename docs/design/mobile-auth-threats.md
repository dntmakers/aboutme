# Mobile sign-in threats

Status: Accepted (2026-12-25). Traces each attacker against
[mobile sign-in](mobile-auth.md) and the app's
[local storage](mobile-sync.md#local-storage). The base rules are in
[security](security.md).

## Invariants

1. Only an app the domain approves can receive a code, and a code works only
   with the verifier of the app that asked for it. Android versions below 12 do
   not guarantee the first half; see [residual risks](#residual-risks).
2. A person presses Continue on the server's own page, after signing in there,
   for every code.
3. No credential reaches the database, a log, a backup or an error in a usable
   form.
4. A native token reaches only the listed operations. None of them changes how
   the account signs in, or creates another credential.
5. Ending a session, by any existing route, ends its tokens, its stream and its
   unexchanged code by the next request or frame.
6. A request authenticated by a cookie always passes CSRF.

## Attackers

| Attacker                                      | Path                                                                                        | What stops or limits it                                                                                                                                                                                                                                                                                                                             |
| --------------------------------------------- | ------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anonymous visitor                             | Guesses codes or tokens; floods the unauthenticated exchange                                | 256-bit values, exact shape check before lookup, uniform failure, per-address admission, 4 KiB bodies                                                                                                                                                                                                                                               |
| Anonymous visitor                             | Sends the owner a prepared `/authorize/app` link                                            | The page asks for Continue; the code goes only to the genuine app, which rejects a `state` it did not create. The attacker holds the verifier but never the code                                                                                                                                                                                    |
| Anonymous visitor                             | Uses the redirect as an open redirect                                                       | One exact redirect; invalid parameters never redirect                                                                                                                                                                                                                                                                                               |
| A website the owner visits                    | Posts the approval, or calls the API with the owner's cookie and an invented header         | Approval needs the CSRF token and exact Origin. An `Authorization` header moves a listed operation to bearer mode, where the cookie is refused; elsewhere it is ignored and CSRF applies. The API answers no CORS preflight                                                                                                                         |
| Another signed-in user                        | Signs the owner's app in to the attacker's account, to collect what the owner writes        | The app accepts only its own `state`. A person handed a phone already signed in elsewhere sees the account name on the resume list and in Settings                                                                                                                                                                                                  |
| Another signed-in user                        | Uses a code for their account to refresh the owner's proof, or reads another account's rows | Reauth requires the code's user to equal the session's user; every query stays scoped by the owner                                                                                                                                                                                                                                                  |
| Hostile resume content                        | Text, HTML or a link from an assistant or import reaches the app                            | The app has no web view. Text is parsed to a closed model; only `https`, `mailto` and `tel` links open, after a tap, in the system. A PDF comes only from the server's renderer                                                                                                                                                                     |
| Stolen browser session                        | Approves a native session for a longer foothold                                             | Approval needs a sign-in and factor proof within 15 minutes, which a stolen cookie alone cannot renew. The new row appears in the device list, and the browser session's revocation cancels an unexchanged code                                                                                                                                     |
| Stolen access token                           | Calls the API                                                                               | 15 minutes, the listed operations, no sign-in change. While the session's proof is recent it could delete the account, as a stolen cookie could. The owner ends the session from any device                                                                                                                                                         |
| Stolen refresh token                          | Refreshes in place of the app                                                               | The server never forgets a retired token while the session exists, so whichever side presents one ends the session: the owner with a token the thief already spent, or with an unused pair the thief displaced, at any age. A thief keeps access only until the owner next opens the app, ends the session from the device list, or the 90 days end |
| Stolen assistant token                        | Tries native operations                                                                     | Different prefix and table; refused before lookup, with `404` on proposal routes                                                                                                                                                                                                                                                                    |
| Network position                              | Reads or changes traffic; blocks a refresh response                                         | TLS with the system's roots, no user-installed roots on Android, no cleartext, HSTS as today. A blocked response is repeated safely. There is no certificate pinning, because the edge renews its certificate often and a wrong pin locks every owner out                                                                                           |
| Compromised server container                  | Reads tokens in requests and memory                                                         | The same reach as over cookies today. No new secret exists; the association files hold public values                                                                                                                                                                                                                                                |
| Database writer without application keys      | Inserts a session with a digest it knows                                                    | Possible, as it is for browser sessions: a digest is not a keyed value. This design adds no protection and no new reach beyond a writer who can already insert a browser session                                                                                                                                                                    |
| Leaked backup                                 | Uses stored credentials                                                                     | Digests of random 256-bit values cannot be reversed. A phone backup holds no token, journal or cache                                                                                                                                                                                                                                                |
| Stolen phone, locked                          | Reads app data                                                                              | The Keychain entry and app files are unreadable while locked on iOS; Android encrypts storage under the device lock. A phone without a lock has no such protection                                                                                                                                                                                  |
| Stolen phone, unlocked                        | Uses the app as the owner                                                                   | Full resume access, publishing included, until the owner ends the session. Deleting the account and releasing an address ask for a new sign-in and factor. The session ends after 30 idle days. The app has no lock of its own; the device lock is the control                                                                                      |
| Malicious app that claims the same scheme     | Registers `vn.aboutme.app` or intercepts the callback                                       | Production uses no scheme. iOS gives the claimed link only to the app named in the domain's file by team ID, Android 12 to the app named there by certificate, with the limit under [residual risks](#residual-risks)                                                                                                                               |
| Malicious app that sends its own callback     | Starts the app's callback activity on Android with an intent for the claimed address        | Android limits which app receives a web link, not which app may send one. `state` is the binding: a callback without the pending value ends that sign-in, and its code is never exchanged. The app can only make a sign-in fail                                                                                                                     |
| Malicious app that starts its own flow        | Opens the genuine sign-in page with its own verifier                                        | The code goes to the genuine app, which does not know the `state` and discards it, or to the fallback page in the browser. It expires in 60 seconds. The Android limit is under [residual risks](#residual-risks)                                                                                                                                   |
| Malicious app that shows a false sign-in page | Collects the password in its own view                                                       | Outside this protocol, as for any phishing. The genuine app never asks for a password itself, and an enrolled passkey does not work there                                                                                                                                                                                                           |
| Repackaged copy of this open-source app       | Signs in as `vn.aboutme.app`                                                                | Its certificate or team ID differs, so the system does not verify it for the callback, with the same Android limit. A self-hosted server sets its own values                                                                                                                                                                                        |

## Residual risks

- A rooted or jailbroken phone, or a malicious default browser, sees what the
  owner sees. The server cannot detect either reliably, and the app does not
  try.
- On Android 11 and earlier an app the domain never verified can receive a web
  link: when it is the only match, the default, or the person's choice in the
  system's
  [dialog](https://developer.android.com/training/app-links/create-deeplinks).
  [From Android 12](https://developer.android.com/about/versions/12/behavior-changes-all#web-intent-resolution)
  the link opens in the browser unless the domain verified the app or the person
  associated the domain with it in system settings, and they must first
  [remove the association](https://developer.android.com/training/app-links/verify-applinks#request-user-associate-app-with-domain)
  of a genuine app that is installed and verified. A malicious app that receives
  the link after starting the flow itself holds the verifier, and gets a session
  once the owner presses Continue. The app needs Android 12, and the approval
  page refuses a browser that reports an older Android. That check is only as
  good as the browser: one without
  [User-Agent Client Hints](https://wicg.github.io/ua-client-hints/), or one
  that withholds the version, passes, and the malicious app can choose which
  browser it opens. What remains then is Continue on the genuine page, the
  recent sign-in and factor, and the new row in the device list.
- A Custom Tab depends on Android having verified the link at install. When that
  failed, sign-in ends on the fallback page. It fails closed and the person can
  try again after the system verifies the app.
- On Android any installed app can end a pending sign-in by sending a callback
  the app did not ask for. It learns nothing and signs nobody in, and the person
  starts again.
- Sign-out in the app leaves the browser signed in. The app says so.
- A copied, unlocked phone image taken while the journal holds unsent text
  exposes that text.
