# Mobile app

Status: Accepted (2026-12-25). The iOS and Android app in `apps/mobile`, built
with Flutter against `/api/v1`. [Mobile sign-in](mobile-auth.md) owns the
session contract, [mobile saving and offline](mobile-sync.md) the queue and
local storage, [mobile delivery](mobile-delivery.md) the API client, CI and the
stores, and the [mobile UI](ui/mobile-app.md) layout, tokens, states and copy.
[ADR 0034](../adr/0034-native-app-sessions.md) records the session decision.

The app lets an owner write, check, publish and share the same resumes the web
editor holds. It adds no resume feature, no second renderer and no second save
rule. Its application identifier is `vn.aboutme.app` on both platforms.

## Screens

Paths are in-app routes. No path is a public URL, and no web link opens one.

| Screen             | Route                                         | Purpose                                                                                                                 |
| ------------------ | --------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| Start              | `/start`                                      | Product line, Sign in, Create account, language. The only screen without a session                                      |
| Update required    | `/update`                                     | Shown when the server no longer supports this build; links the store                                                    |
| Resumes            | `/resumes`                                    | Up to three resumes with public or draft mark, pending proposal count and save state; New resume, rename, delete, share |
| New resume         | `/resumes/new`                                | Title and resume language, then a blank resume                                                                          |
| Resume             | `/resumes/:id`                                | Two views, Edit (outline) and Preview (PDF); save state, Publish, and a menu                                            |
| Resume details     | `/resumes/:id/details`                        | Title and resume language                                                                                               |
| Personal details   | `/resumes/:id/personal`                       | Name, headline, contacts in order, photo with crop                                                                      |
| Section            | `/resumes/:id/sections/:key`                  | Heading, entries in order, add, reorder, hide; Add from Projects in a project section                                   |
| Entry              | `/resumes/:id/sections/:key/entries/:entryId` | One entry's fields; link state and refresh for a library project                                                        |
| Text               | Full-screen page over Entry or Section        | One rich text field: bold, italic, underline, lists, link                                                               |
| Arrange            | `/resumes/:id/arrange`                        | Add, remove, order and place sections                                                                                   |
| Conflict           | Full-screen page over any resume screen       | Latest value beside the owner's value for one held change                                                               |
| Publish            | `/resumes/:id/publish`                        | Address, visibility switches, page title and icon; publish, update, unpublish                                           |
| Share              | Sheet over Resumes or Resume                  | Open public page, copy link, share link, share PDF                                                                      |
| History            | `/resumes/:id/history`                        | Checkpoints by time, cause and actor; delete one or clear                                                               |
| Version            | `/resumes/:id/history/:checkpointId`          | Read-only outline of one checkpoint; Restore                                                                            |
| Proposed changes   | `/resumes/:id/proposals`                      | Accept, reject, or dismiss an assistant's changes; present when the server offers review                                |
| Views              | `/resumes/:id/views`                          | Daily view counts                                                                                                       |
| Projects           | `/projects`                                   | The private project library                                                                                             |
| Project            | `/projects/:id`, `/projects/new`              | One project's fields, evidence as a read-only list, resumes that use it, delete                                         |
| Tracks             | `/tracks` and `/tracks/:id`                   | Present when the server offers tracks; see [optional features](#optional-features)                                      |
| Settings           | `/settings`                                   | Account, language, theme, devices, connected assistants, sign-in and security on the web, privacy, about, sign out      |
| Devices            | `/settings/devices`                           | Every live session; end one or all                                                                                      |
| Connected agents   | `/settings/agents`                            | Assistants with access; revoke                                                                                          |
| Delete account     | `/settings/delete-account`                    | Consequences, typed confirmation, recent sign-in, result                                                                |
| Licences and about | `/settings/about`                             | Version, source code, licences, Terms and Privacy links                                                                 |

## Navigation

```mermaid
flowchart TD
  Launch{Session on this device?} -- no --> Start
  Launch -- yes --> Shell
  Launch -- build unsupported --> Update[Update required]
  Start -- system browser --> Shell
  subgraph Shell[Bottom bar]
    Resumes
    Projects
    Settings
  end
  Resumes --> New[New resume] --> Resume
  Resumes --> Resume
  Resume --> Personal & Section & Arrange & Publish & History & Proposals & Views
  Section --> Entry --> Text
  History --> Version
  Projects --> Project
  Settings --> Devices & Agents & DeleteAccount
```

- The bottom bar has three destinations, Resumes, Projects and Settings, and a
  fourth, Tracks, between Projects and Settings when the server offers tracks.
  Each keeps its own back stack. It hides on Resume and every screen below it,
  so the keyboard and the save state have the room.
- Edit and Preview are two views of one Resume screen, not two routes; the
  chosen view survives going into a section and back.
- Back always leaves a screen at once. An unsent edit stays in the queue, so
  leaving never asks and never loses work ([saving](mobile-sync.md)).
- Session loss covers the current screen with a sign-in page. Signing in to the
  same account returns to the same screen with the queue intact.
- The app registers no web link except the sign-in callback, so a shared resume
  link always opens in a browser, as it does for every visitor.
- From 840 dp wide, the bar becomes a side rail, and Resume shows the outline
  beside the open section. No other screen changes structure.

## Module layout

The structure follows Flutter's
[architecture guide](https://docs.flutter.dev/app-architecture/guide): views and
view models, repositories, and services, in one Dart package.

```text
apps/mobile/
  pubspec.yaml, pubspec.lock     exact dependency versions
  android/, ios/                 platform projects
  assets/fonts/                  the two interface fonts and their licences
  scripts/                       OpenAPI to Dart generator and its drift check
  lib/
    main.dart                    starts the app
    app/                         dependency wiring, router, lifecycle, theme mode
    l10n/                        Vietnamese and English message files
    api/generated/               generated models and operations
    api/                         transport, errors, server-sent events, headers
    session/                     sign-in, token store, refresh, session state
    storage/                     journal and cache files, wipe
    document/                    resume document helpers, paths, rich text
    editing/                     commands, queue, reconcile, conflicts, barrier
    repositories/                resumes, projects, publish, history, proposals,
                                 views, account, tracks
    ui/core/                     tokens, theme, buttons, sheets, status, seal
    ui/start/  ui/resumes/  ui/resume/  ui/entry/  ui/arrange/  ui/preview/
    ui/publish/  ui/history/  ui/proposals/  ui/projects/  ui/settings/
    ui/tracks/
  test/                          mirrors lib/, with fakes and fixtures
  integration_test/              smoke flows against a fake server
```

Each `ui/<feature>/` holds `<name>_screen.dart`, `<name>_view_model.dart` and a
`widgets/` folder. Every file that is not generated and not a test stays under
700 lines; `scripts/check-lengths.sh` counts `.dart` files with that limit.

Dependencies point one way: `ui` uses `repositories` and `ui/core`;
`repositories` use `editing`, `api` and `storage`; `editing` uses `document`.
`editing` and `document` import no Flutter library, so their tests are plain
Dart. No view imports `api`. A test reads the import lines and fails on a
reversed edge.

## Scope

| Area               | In the app                                                                                                                   | On the web                                                                             |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| Account            | Sign in through the browser, sign out, devices, delete the account                                                           | Registration, email verification, password, provider links, second factor, data export |
| Resumes            | List, create blank, rename, language, delete                                                                                 | Create from a template or sample, LinkedIn import, language twin                       |
| Content            | Personal details, contacts, photo and crop, every section type, entries, rich text, order, hide                              | The same                                                                               |
| Layout             | Add, remove, order and place sections                                                                                        | Templates, fonts, colors, spacing, headings, page size and every other customization   |
| Projects           | Library list, create, edit, delete; link, refresh and unlink in a resume                                                     | The same, and attach, order, recheck or remove GitHub evidence                         |
| Publishing         | Address, public, PDF download, search and AI discovery, sign in to view, showcase, page title and icon; update and unpublish | The same                                                                               |
| Reading the result | Preview as PDF, open the public page in the browser, share the link or the PDF, view counts                                  | Live preview beside the editor                                                         |
| History            | List, read, restore, delete, clear                                                                                           | The same, with the version drawn by the renderer                                       |
| Proposed changes   | Accept, reject and dismiss, per change or all                                                                                | The same                                                                               |
| Assistants         | List and revoke                                                                                                              | Approve a connection, the connection guide                                             |
| Everything else    | Links that open the browser                                                                                                  | Home, Library, showcase, guide, Terms, Privacy, Verify                                 |

Design controls stay on the web because each one is judged against the drawn
page, and the app has no live preview. Factor, password and provider management
stay there because they change how every session is obtained
([mobile sign-in](mobile-auth.md#what-a-native-session-may-do)). The review
setting is a publish setting, so the app's Publish screen shows it too once the
server offers review.

The app sends only fields it edits, through the same granular commands as the
web, so a value it has no control for is never dropped or reset.

### Optional features

`GET /capabilities` decides what appears. The app hides a feature whose field is
false or absent and never guesses from a `404`.

| Feature          | Shown when       | Without it                                        |
| ---------------- | ---------------- | ------------------------------------------------- |
| Proposed changes | `changeReview`   | No panel, no count, no review switch              |
| Connected agents | `agentAccess`    | No settings row                                   |
| Sign in to view  | `signInToView`   | The switch is hidden                              |
| GitHub evidence  | `githubEvidence` | Projects show no evidence list                    |
| Tracks           | `tracks`         | Three destinations; no route, text or empty state |

The [tracks contract](tracks-contract.md) owns the tracks routes. Their
operations are on the native list in
[mobile sign-in](mobile-auth.md#what-a-native-session-may-do).

## Preview, public page and sharing

The server renderer stays the only renderer
([ADR 0002](../adr/0002-system-architecture.md)). Preview is the PDF from
`GET /resumes/{id}/pdf`, drawn page by page by the platform's own PDF code. The
app holds no template, resume font, layout rule or page HTML, and embeds no web
view.

- Opening Preview first flushes the queue, then requests the PDF for the saved
  revision. With an unsent change it shows the last saved PDF and says that the
  latest edits are not in it.
- The PDF is kept for its resume and revision until a newer revision is adopted.
  While Preview is visible, a new revision requests one more PDF, at most one
  every 10 seconds, inside the [server limit](budgets.md#runtime-bounds) of 10 a
  minute. A `429` or `503` waits for `Retry-After` and offers Try again.
- Download on the web and Share PDF in the app use the same bytes. The file name
  comes from `Content-Disposition`.
- A PDF drawn as an image has no text for a screen reader, so Preview also names
  each page, and its Edit view holds the same content as text.
- The public page opens in the system browser, outside the app, so its privacy
  rules and view counting stay those of any visitor. Copy link and Share link
  use the canonical address.
- A checkpoint is shown as labelled fields and formatted text, in section order.
  It is content, not a drawing of the page, and says so.

## Editing

The app uses the editing rules of the web: fields commit on blur or Done, rich
text also after a 400 ms pause, controls on change. Partial drafts save. The
server's validation is final; the app checks lengths and required date starts
only to place an error beside its field.

**Rich text.** The [sanitizer contract](security.md) allows paragraphs, line
breaks, bold, italic, underline, two list kinds and links. The Text screen uses
`flutter_quill` with a toolbar of exactly those controls. `document/rich_text`
converts between stored HTML and the editor's model and emits only allowed tags,
attributes and URL schemes. A line break inside a paragraph is held as U+2028.

Before a field opens for editing, the converter turns its HTML into the model
and back. When the result differs from the stored HTML after the same
normalization, the field opens read-only and offers to edit it on the web, so
opening a field never changes text the app cannot express. The converter's tests
run the shared `hostile-corpus.json` and every fixture in `packages/schema`.
Pasted text enters as plain text.

**Photo.** The system photo picker supplies one image without a library or
camera permission. The picker re-encodes it at 1,600 px and JPEG quality 85. A
picture still over the [upload bounds](budgets.md) is redrawn smaller as PNG
until it fits. The app uploads it once and sets the crop with drag, pinch or
labelled buttons, on a page that does not scroll. The server's normalization and
metadata removal are unchanged.

**Projects.** Linking, refreshing and unlinking use the
[projects contract](projects-contract.md#owner-api). Saving a project that a
published resume shows names those resumes before the save, as the web does.

## State

Each screen has one view model, a `ChangeNotifier`, that reads repositories and
exposes immutable view state. `provider` supplies repositories and view models
at the narrowest subtree. `go_router` owns routes and the per-tab back stacks.
There is no global mutable store beyond the repositories: `SessionRepository`,
`ResumeRepository` with one `ResumeQueue` per open resume, `ProjectRepository`,
`HistoryRepository`, `ProposalRepository`, `PublishRepository`,
`ViewsRepository`, and `AccountRepository`.

A `ResumeQueue` outlives its screens. It ends when it is empty and no screen
uses it, and it is rebuilt from the journal at start.

## Dependencies

Direct packages are pinned to exact versions in `pubspec.yaml`, and
`pubspec.lock` is committed. Flutter is pinned at 3.50.4 with Dart 3.14.4 in
`.tool-versions`; a newer patch replaces the pin in its own change.

| Package                         | Version        | Use                                                                      |
| ------------------------------- | -------------- | ------------------------------------------------------------------------ |
| `flutter_web_auth_2`            | 6.1.0          | System browser sign-in with an `https` callback on both platforms        |
| `flutter_secure_storage`        | 11.2.0         | Token storage in the Keychain or behind an Android Keystore key          |
| `http`, `crypto`                | 1.7.0, 3.0.8   | Transport and event stream; SHA-256 for PKCE                             |
| `go_router`, `provider`         | 18.2.1, 6.1.6  | Navigation and dependency injection, both from Flutter's recommendations |
| `flutter_quill`, `html`         | 11.6.0, 0.15.8 | Rich text editing and HTML parsing for its converter                     |
| `pdfx`                          | 2.11.1         | PDF pages through `PdfRenderer` and Core Graphics; no bundled engine     |
| `image_picker`                  | 1.2.4          | System photo picker                                                      |
| `path_provider`                 | 2.1.7          | Private file locations                                                   |
| `url_launcher`, `share_plus`    | 6.3.3, 13.3.1  | Browser links and the share sheet                                        |
| `package_info_plus`             | 10.2.2         | Version and build number                                                 |
| `flutter_localizations`, `intl` | SDK, 0.20.3    | Interface messages and dates; the SDK decides the `intl` version         |
| `material_ui`                   | 1.14.0         | Material components, which Flutter ships outside its SDK                 |
| `characters`                    | 1.4.1          | Cutting text and counting its length by what a person sees as a letter   |
| `flutter_lints` (development)   | 6.0.0          | Analyzer rules                                                           |

Saving the PDF uses no package: the app's own platform channel opens Android's
`ACTION_CREATE_DOCUMENT` or iOS's `UIDocumentPickerViewController` and copies
one file, which a file-picker package would wrap with much more native code.
Android may end the activity while its picker is open, so the activity keeps its
own copy of the PDF and finishes the save when it is created again; a copy that
fails deletes the empty file. All packages are MIT, BSD or Apache licensed. A
new direct package needs a reason in this table. The package tree must contain
no analytics, advertising, crash or attribution SDK, and a test fails on a
denied name in `pubspec.lock`.

## Platforms

| Platform | Minimum           | Reason                                                                                                                                                                                                                         |
| -------- | ----------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| iOS      | 17.4              | The first version whose system sign-in accepts an [`https` callback](<https://developer.apple.com/documentation/authenticationservices/aswebauthenticationsession/callback/https(host:path:)>) tied to the app's domain        |
| Android  | 12 (API level 31) | From this version a web link opens an app only when the domain verified it or the person associated it in settings ([web intents](https://developer.android.com/about/versions/12/behavior-changes-all#web-intent-resolution)) |

Both are above what
[Flutter 3.50 supports](https://docs.flutter.dev/reference/supported-platforms)
(iOS 15, API level 24), because an older system would need the private-scheme
callback that [mobile sign-in](mobile-auth.md#redirect) rejects. An older phone
keeps the web app. The Android target level follows the Flutter default and is
at least 36, which
[Google Play requires](https://developer.android.com/google/play/requirements/target-sdk).
Phones are the design target; tablets work through the 840 dp rule, and the app
does not lock orientation.

## Languages

The interface exists in Vietnamese and English. The first start follows the
device's preferred languages and falls back to Vietnamese; the choice in the app
then wins, and it is passed to the sign-in page. Interface language never
changes resume language or data ([localization](localization.md)). Messages live
in `l10n/app_vi.arb` and `app_en.arb`; a test requires equal keys and
placeholders, and a second test rejects a string literal in a widget's text or
semantics argument.

The server's English `message` is never shown. The app maps each error `code` to
its own copy and falls back to one general message.

## Accessibility

Accessibility is a release requirement, as it is on the web.

- Every control has a name, role, value and state for VoiceOver and TalkBack.
  Save state, conflicts and failures are announced once, politely, when they
  change.
- Touch targets are at least 48 by 48 dp. Reordering has Move up and Move down
  in each row's menu as well as dragging. Cropping has labelled buttons.
- Text follows the system size to 200 percent without clipping, and rows wrap
  rather than truncate a field's value.
- Text contrast is at least 4.5 to 1 and control edges at least 3 to 1 in both
  themes. Nothing is told by color alone.
- Focus moves to a new screen's title, to the first field in error after a
  refused save, and back to its opener when a sheet closes.
- Reduced motion removes the press and slide effects.

## Privacy

The app sends requests only to the aboutme origin. It has no analytics, crash,
push, advertising or font service, no device identifier, and asks for no
permission. A crash leaves no report with aboutme; the platform's own opt-in
reports stay between the person and the store. Logs in release builds hold no
address, token, name or resume text.

The server receives what a browser sends: the address, and a `User-Agent` of
`aboutme-app/<version> (<build>; <ios|android>; <system version>)`, which
appears in the owner's device list. The privacy notice, in both languages,
describes the app's local copy and its removal before the app ships.

## Tests

- Plain Dart tests cover `editing`, `document`, `session` and `api` with fakes,
  and run the reconcile cases listed in [saving](mobile-sync.md#tests).
- Widget tests cover each screen's loading, empty, error, offline and conflict
  states in both languages, both themes and at 200 percent text size, with
  Flutter's `meetsGuideline` checks for tap targets, labels and contrast.
- `integration_test` runs sign in, edit, conflict, publish and delete against an
  in-process fake server that follows the OpenAPI fixtures.
- The owner's checks on real devices are listed in
  [mobile delivery](mobile-delivery.md#owner-checks).
