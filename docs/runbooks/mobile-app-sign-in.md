# Mobile app sign-in

This runbook turns sign-in for the iOS and Android app on or off in production.
[Mobile sign-in](../design/mobile-auth.md) owns the design and
[mobile delivery](../design/mobile-delivery.md#what-the-owner-must-do) the store
accounts that give the values below. The feature is off by default, and the web
works the same either way.

## Settings

The owner sets these in `/etc/aboutme/flags.env` on the host. All are public
values; none belongs in the secret files.

| Setting                          | Value                                                                                                                                             |
| -------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| `NATIVE_APP_ENABLED`             | `true` or `false`, the default                                                                                                                    |
| `NATIVE_APP_IOS_APP_ID`          | `<team ID>.vn.aboutme.app`, with the 10-character Apple team ID. Blank keeps iOS off                                                              |
| `NATIVE_APP_ANDROID_CERT_SHA256` | SHA-256 digests of the signing certificates, as 32 colon-separated hexadecimal bytes, 1 to 8 of them separated by commas. Blank keeps Android off |
| `NATIVE_APP_MIN_BUILD_IOS`       | The smallest supported iOS build number; default `1`                                                                                              |
| `NATIVE_APP_MIN_BUILD_ANDROID`   | The same for Android                                                                                                                              |
| `NATIVE_APP_DEV_REDIRECT`        | Local development only. Never set it on the host                                                                                                  |

Android needs two digests, both shown in Play Console for Play App Signing: the
app signing certificate, which signs what the store delivers, and the upload
certificate, which signs a build installed directly.

The deploy checks `flags.env` before any downtime. It stops when a value is
malformed, the feature is on with neither platform set, or the development
redirect is on. The server refuses the same values at start, except that it
accepts the development redirect on a loopback origin.

## Turn on

1. Deploy a release that has mobile app sign-in, with the feature off, and
   confirm the site is healthy. Its migration only adds, and it needs no
   [release floor](../design/release-floors.md).
2. Set the platform values and `NATIVE_APP_ENABLED=true` in
   `/etc/aboutme/flags.env`.
3. [Deploy](deploy.md) the same tag again so the server reads them.
4. Run the checks below.

Set the Android digests before a build reaches testers. Android 14 and earlier
read the association file only when the app is
[installed or updated](https://developer.android.com/training/app-links/verify-applinks),
so a phone that installed the app first must reinstall it.

## Check

```sh
curl -fsS https://aboutme.vn/api/v1/capabilities
curl -fsSi https://aboutme.vn/.well-known/apple-app-site-association
curl -fsSi https://aboutme.vn/.well-known/assetlinks.json
curl -sSi https://aboutme.vn/oauth/native/callback
curl -sSi https://aboutme.vn/api/v1/auth/native/authorization
curl -sSi -X POST -H 'Content-Type: application/json' -d '{}' \
  https://aboutme.vn/api/v1/auth/native/refresh
```

- Capabilities holds `nativeApp` with both minimum builds, not `null`.
- Each association file answers `200` as `application/json` without a redirect,
  and names the app ID or package with the digests you set. The file of a
  platform left blank answers `404`.
- The callback answers `400` with a plain text line in Vietnamese and English.
- The authorization read and the refresh answer `400 native_request_invalid`. A
  `404` means that the feature is still off.

Then, on one iPhone and one Android phone with a build signed for its store and
an account that is not the owner's:

1. Sign in. The browser returns to the app by itself. If it stays on the
   callback line, the phone has not verified the domain: compare the digests or
   team ID with the build, reinstall the app and try again.
2. Open Devices on the web. The phone is listed as the aboutme app.
3. End that session from the web. The app signs out at its next request.

The [owner checks](../design/mobile-delivery.md#owner-checks) hold the full list
before a store release.

## Stop an old build

Raise the platform's minimum build and deploy the same tag again. The app
compares its own build with the value from capabilities. This asks an old build
to update; it does not block its requests.

## Turn off

Set `NATIVE_APP_ENABLED=false` and deploy the same tag again. Native routes and
both files answer `404`, and every app request is refused as signed out. Browser
sessions are untouched. Off signs every app out: when the server starts, it
revokes all app sessions and logs `native app access is off` with their number.
If the feature returns, each person signs in again. Wait for that line before
turning the feature back on; `ending native app sessions failed; retrying` means
that some may remain, and the server tries again every minute. Its `timed_out`
says that another transaction held a session for a minute, and `sqlstate` names
a database error.
