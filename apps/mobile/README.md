# apps/mobile

The aboutme app for iOS and Android, written in Flutter. It uses the same
`/api/v1` contract as the web app and signs in through the system browser.

- [Mobile app](../../docs/design/mobile-app.md): screens, module layout, state,
  languages, privacy and tests
- [Mobile sync](../../docs/design/mobile-sync.md): saving, offline work and
  local storage
- [Mobile sign-in](../../docs/design/mobile-auth.md)
- [Mobile delivery](../../docs/design/mobile-delivery.md): API client, CI and
  store builds

## Work on it

Run these in this directory with the Flutter version in the root
`.tool-versions`:

```bash
flutter pub get --enforce-lockfile
dart format lib test integration_test
flutter analyze --fatal-infos
flutter test
```

`flutter run` starts a debug build, `vn.aboutme.app.dev`, against
`https://aboutme.vn`. A claimed link opens only a build that the site lists, so
sign-in needs a signed build. `integration_test/` runs the main flows on a
device against a fake server and needs no account.

## Platforms

The app needs iOS 17.4 or Android 12 (API level 31). Sign-in returns through a
claimed link, and Android enforces its verification only from version 12; see
[platforms](../../docs/design/mobile-app.md#platforms).

## Copy

Every string comes from the tables in `docs/design/ui/mobile-app-copy*.md`.
Change the table, then write the ARB files:

```bash
python3 -I scripts/copy-to-arb.py --write
```

Strings the tables do not hold yet wait in `scripts/copy-awaiting-spec.md`.
`--check` fails when the ARB files differ from the tables.
`node --no-warnings tool/web-copy.mjs` compares the shared strings with the web
app.
