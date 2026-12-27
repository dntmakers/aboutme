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

## Before a store build

On the clean, tagged commit, pass the check the same arguments as
`flutter build`:

```bash
scripts/check-store-build.sh mobile-vX.Y.Z [flutter build arguments]
```

It refuses a build whose `ABOUTME_ORIGIN` is not `https://aboutme.vn`, in the
source, in those arguments, or in what the last Flutter build left for Xcode.

## Data the store forms must name

`ios/Runner/PrivacyInfo.xcprivacy` declares what the app stores and sends. Give
the same answers in App Store Connect and in Google Play's data safety form. All
of it is linked to the owner, used only for the app to work, and never used for
tracking.

| Data               | App Store type     | Google Play type                           | Where it comes from                |
| ------------------ | ------------------ | ------------------------------------------ | ---------------------------------- |
| Name               | Name               | Personal info: Name                        | Resume, account                    |
| Email address      | Email Address      | Personal info: Email address               | Resume, account                    |
| Phone number       | Phone Number       | Personal info: Phone number                | Resume contact details             |
| Address            | Physical Address   | Personal info: Address                     | Resume contact details             |
| Account identifier | User ID            | Personal info: User IDs                    | Account, username                  |
| Photo              | Photos or Videos   | Photos and videos: Photos                  | Resume photo the owner picks       |
| Everything written | Other User Content | App activity: Other user-generated content | Resumes, projects, growth tracking |

The app collects no location, contacts, usage data, diagnostics or advertising
identifier. The owner can delete the account and its data in Settings.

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
