# Mobile app UI

Status: Accepted (2026-12-25) and built; not yet checked on a device. The
layout, theme, states and copy of the Flutter app on iOS and Android.

| Fact                                                                 | Owner                                                                                          |
| -------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Routes, scope, optional features, packages, platform minimums        | [Mobile app](../mobile-app.md)                                                                 |
| Browser sign-in, recent sign-in, what a native session may call      | [Mobile sign-in](../mobile-auth.md)                                                            |
| Queue, journal, offline table, local storage                         | [Mobile saving and offline](../mobile-sync.md)                                                 |
| Navigation map, theme, type, accessibility, gestures, public effects | This page                                                                                      |
| The screens and their states, and the Share sheet                    | [Screens](mobile-app-screens.md), [review, projects and tracks](mobile-app-screens-library.md) |
| Shared widgets and links to the web                                  | [Components](mobile-app-components.md)                                                         |
| Every string, in Vietnamese and English                              | [Copy](mobile-app-copy.md)                                                                     |
| Identity rules and web token values                                  | [ADR 0020](../../adr/0020-application-visual-identity.md), [tokens](typography-and-tokens.md)  |

The app keeps the web identity: the main color acts, ink selects, the accent
tint locates, the red publishes, and state is a mark, never a color. Sizes are
logical pixels (dp on Android, pt on iOS).

## Navigation map

The [route table and diagram](../mobile-app.md#navigation) name the screens.
This table adds how each one is presented and where Back leads.

| Screen                                                        | Opened from                                           | Presentation                       | Back leads to                         |
| ------------------------------------------------------------- | ----------------------------------------------------- | ---------------------------------- | ------------------------------------- |
| Start                                                         | Launch without a session; after sign-out or deletion  | Root, no bar                       | Leaves the app                        |
| Update required                                               | Any screen, when the server refuses this build        | Root cover, no bar                 | Leaves the app                        |
| Session cover                                                 | Any screen, when the session ends                     | Full-screen cover over the screen  | Leaves the app                        |
| Resumes, Projects, Tracks, Settings                           | Bottom bar                                            | Tab roots, each with its own stack | See [back](#system-back-and-gestures) |
| New resume                                                    | Resumes: Create resume                                | Push                               | Resumes                               |
| Resume                                                        | A resume card; New resume on success                  | Push; the bottom bar hides         | Resumes                               |
| Resume details, Personal details, Section, Arrange, Publish   | Resume: outline rows, menu, Publish button            | Push                               | Resume                                |
| History, Proposed changes, Views                              | Resume menu; the proposals banner; a card's count     | Push                               | Resume                                |
| Entry                                                         | Section: an entry row, Add entry                      | Push                               | Section                               |
| Version                                                       | History: a version row                                | Push                               | History                               |
| Text                                                          | Entry or Section: a rich text field                   | Full-screen page with Done         | The field's screen                    |
| Photo crop                                                    | Personal details: after choosing a photo, or Crop     | Full-screen page with Cancel, Save | Personal details                      |
| Conflict                                                      | The conflict banner on any resume screen              | Full-screen page with Close        | The screen under it                   |
| Share                                                         | Resume app bar; a resume card's menu; Publish success | Bottom sheet                       | The screen under it                   |
| Project, Track                                                | A row in Projects or Tracks; New project, New entry   | Push; the bottom bar stays         | The list                              |
| Start a project, Add to a project                             | A track row's menu                                    | Full-screen page with Cancel       | Tracks                                |
| Devices, Connected agents, Delete account, Licences and about | Settings rows                                         | Push; the bottom bar stays         | Settings                              |
| Pickers, row menus, Add section, link editor, recent sign-in  | Their control                                         | Bottom sheet                       | The screen under it                   |
| Confirmations                                                 | Their action                                          | Dialog                             | The screen under it                   |

- The bottom bar shows Resumes, Projects, Tracks when the server offers it, and
  Settings, in that order, with labels always visible. A destination is never
  disabled; an empty one explains itself. Switching tabs keeps each stack, and
  pressing the current tab pops its stack to the root.
- From 840 dp wide the bar is a navigation rail on the leading edge, 80 dp wide,
  with the same destinations and labels.
- One sheet shows at a time. A sheet that needs another closes first.
- A web link never opens inside the app. It opens the system browser.

## Layout

| Width         | Layout                                                                                              |
| ------------- | --------------------------------------------------------------------------------------------------- |
| 320 to 599 dp | One column, 16 dp side margins. Nothing scrolls sideways at 320 dp                                  |
| 600 to 839 dp | One column held to 560 dp and centered, 24 dp margins                                               |
| From 840 dp   | Rail, then content held to 640 dp. Resume shows the outline in a 360 dp pane beside the open screen |

- Spacing follows the 8 dp module: 4, 8, 12, 16, 24 and 32 dp. Fields sit 16 dp
  apart, a hint 6 dp under its control, groups 24 dp apart.
- The app draws edge to edge. Content keeps clear of the system insets; bars
  paint their ground under them. Status bar icons are dark in the light theme
  and light in the dark theme.
- The top app bar is 56 dp high, on `surface`, with no shadow; it gains a 1 dp
  `outlineVariant` bottom rule once content scrolls under it. Its title follows
  the platform: centered on iOS, leading on Android.
- The bottom bar is 64 dp high plus the bottom inset, on `surface`, with a 1 dp
  `outlineVariant` top rule.
- A screen's primary action sits in a bottom action bar, 16 dp padding, above
  the inset and above the keyboard. Root screens put their create action in the
  header row under the title. The app has no floating action button.
- The keyboard never covers the focused field or its error: the screen scrolls
  the field into view with 16 dp to spare.

## Theme

`ThemeData` comes from the `material_ui` package with Material 3. One widget set
serves both platforms, so the identity stays one; page transitions, scroll
physics, the photo picker and the share sheet follow each platform. The theme
follows the Theme setting: Match device (the default), Light or Dark.

### Color scheme

Every `ColorScheme` role is set by hand; nothing is generated from a seed. The
tertiary roles repeat the secondary ones, so no stock widget can paint the seal
red.

| `ColorScheme` role                                                               | Web token                   | Light       | Dark        |
| -------------------------------------------------------------------------------- | --------------------------- | ----------- | ----------- |
| `primary`                                                                        | `--primary`                 | `#594BAD`   | `#7267C0`   |
| `onPrimary`                                                                      | `--primary-foreground`      | `#FFFFFF`   | `#FFFFFF`   |
| `primaryContainer`                                                               | `--surface-blush`           | `#ECE2FF`   | `#1C172F`   |
| `secondary`, `tertiary`, `inverseSurface`                                        | `--foreground`              | `#1A1650`   | `#D3CAD0`   |
| `onSecondary`, `onTertiary`, `onInverseSurface`                                  | `--background`              | `#FFFFFF`   | `#0E0A0D`   |
| `secondaryContainer`, `tertiaryContainer`                                        | `--accent`                  | `#F1EFFA`   | `#251B23`   |
| `onPrimaryContainer`, `onSecondaryContainer`, `onTertiaryContainer`, `onSurface` | `--foreground`              | `#1A1650`   | `#D3CAD0`   |
| `error`, `onErrorContainer`                                                      | `--destructive`             | `#914D00`   | `#F0AB72`   |
| `onError`                                                                        | text on that fill           | `#FFFFFF`   | `#0E0A0D`   |
| `errorContainer`                                                                 | `--surface-destructive`     | `#F7F3ED`   | `#2C2020`   |
| `surface`, `surfaceBright`, `surfaceContainerLowest`                             | `--background`              | `#FFFFFF`   | `#0E0A0D`   |
| `surfaceContainerLow`, `surfaceContainer`, `surfaceContainerHigh`                | `--card`                    | `#FFFFFF`   | `#1B1419`   |
| `surfaceContainerHighest`                                                        | `--accent`                  | `#F1EFFA`   | `#251B23`   |
| `surfaceDim`                                                                     | `--surface-mist`            | `#F1EFFA`   | `#151015`   |
| `onSurfaceVariant`                                                               | `--muted-foreground`        | `#55517D`   | `#A3959F`   |
| `outline`                                                                        | `--input`                   | `#7F7AAE`   | `#7E6D7A`   |
| `outlineVariant`                                                                 | `--border`                  | `#E3E0F2`   | `#2E242C`   |
| `inversePrimary`                                                                 | `--brand-text`, other theme | `#AEA7ED`   | `#4F3DA5`   |
| `shadow`                                                                         | shadow base                 | `#1A1650`   | `#000000`   |
| `scrim`                                                                          | `--overlay` base            | `#1A1650`   | `#040203`   |
| `surfaceTint`                                                                    | none; surfaces are flat     | transparent | transparent |

`scaffoldBackgroundColor` is `surface`. The two derived grounds are the web's
color mixes, computed in sRGB: 7 percent `#914D00` in `#FFFFFF`, and 8 percent
`#F0AB72` in `#1B1419`.

### Brand colors

A `ThemeExtension` named `AboutmeColors` holds what Material has no role for.

| Field                                                             | Web token                | Light                                                 | Dark                            |
| ----------------------------------------------------------------- | ------------------------ | ----------------------------------------------------- | ------------------------------- |
| `seal`, `sealPressed`, `onSeal`                                   | `--seal`, `--seal-hover` | `#DE1B5A`, `#C7134D`, `#FFFFFF`                       | `#C42D58`, `#B42650`, `#FFFFFF` |
| `sealText`                                                        | `--seal-text`            | `#C7134D`                                             | `#E2788F`                       |
| `sealTint`                                                        | 7% seal text in card     | `#FBEEF3`                                             | `#291B21`                       |
| `primaryPressed`                                                  | `--primary-hover`        | `#4C3C9C`                                             | `#675BB3`                       |
| `brandText`, `link`                                               | `--brand-text`, `--link` | `#4F3DA5`, `#4336C9`                                  | `#AEA7ED`, `#B59BDB`            |
| `sun`                                                             | `--surface-sun`          | `#FFF2C2`                                             | `#271A07`                       |
| `hairline`                                                        | `--hairline`             | `0x241A1650`                                          | `0x24D3CAD0`                    |
| `ring`                                                            | `--ring`                 | `#1A1650`                                             | `#CDBCD9`                       |
| `pressed`                                                         | 8% of `--foreground`     | `0x141A1650`                                          | `0x14D3CAD0`                    |
| `destructivePressed`                                              | 10% of `--destructive`   | `0x1A914D00`                                          | `0x1AF0AB72`                    |
| `overlay`                                                         | `--overlay`              | `0x8C1A1650`                                          | `0xB8040203`                    |
| `coin`, `coinEdge`, `coinInk`                                     | `--coin` and its pair    | `#FFD23F`, `#E9B416`, `#1A1650`                       | the same                        |
| `chartBar`                                                        | `--chart-bar`            | `#594BAD`                                             | `#8F85D7`                       |
| `logoMark`                                                        | `--logo-mark`            | `#DE1B5A`                                             | `#E2788F`                       |
| `paper`, `paperInk`, `paperMuted`, `paperPressed`, `paperSealInk` | the paper tokens         | `#FFFFFF`, `#171A18`, `#5F6763`, `#F0F2F1`, `#C7134D` | the same; paper never darkens   |

Shadows are `BoxShadow(offset, blur, spread, color)`. Only sheets, menus and
dialogs carry one; cards and buttons are flat.

| Field          | Light                                                         | Dark                                                          |
| -------------- | ------------------------------------------------------------- | ------------------------------------------------------------- |
| `shadowFloat`  | `(0, 16), 24, -14, 0x8C1A1650`                                | `(0, 16), 24, -14, 0xB3000000`                                |
| `shadowDialog` | `(0, 32), 64, -24, 0x801A1650` and `(0, 2), 8, 0, 0x1F1A1650` | `(0, 32), 64, -24, 0xCC000000` and `(0, 2), 8, 0, 0x66000000` |
| `shadowPaper`  | `(0, 1), 2, 0, 0x0F171A18` and `(0, 12), 32, 0, 0x1A171A18`   | `(0, 1), 2, 0, 0x66000000` and `(0, 12), 32, 0, 0x80000000`   |

### Contrast

Every pair is a web pair, so the web
[contrast table](typography-and-tokens.md#contrast) holds. The pairs this theme
adds, light then dark: `onError` on `error` 6.43 and 10.09; `inversePrimary` on
`inverseSurface` 7.49 and 5.16; `sealText` on `sealTint` 5.13 and 5.75; `error`
on `errorContainer` 5.82 and 8.07; `outline` on `surface` 3.96 and 4.08. Never
set `seal` on `errorContainer`, and never white on `coin`.

### Shape and motion

- Pills (`StadiumBorder`): every button, chip, the segmented control and its
  track, the bottom bar indicator, the switch.
- 10 dp: text fields, banners, entry rows and inline panels. 14 dp: dialogs and
  menus. 22 dp: the top corners of a bottom sheet and standalone cards. 2 dp:
  every paper sheet.
- `splashFactory` is `NoSplash`. A press shows the pressed fill (`pressed`,
  `primaryPressed`, `sealPressed` or `destructivePressed`) with a 150 ms color
  change. Sheets, dialogs and pages keep their platform transitions.
- The only authored motion is the stamp: on a successful publish the seal ticket
  lands in 180 ms from scale 1.12 to 1 with a medium haptic, and lifts in 120 ms
  on unpublish. Nothing animates on launch.
- With reduced motion (`MediaQuery.disableAnimationsOf`) the stamp, the pressed
  transition and skeleton pulses are instant, and page transitions fade.

## Type and fonts

The interface font is Plus Jakarta Sans with Be Vietnam Pro as
`fontFamilyFallback`; the seal ticket uses Be Vietnam Pro. The web interface
already sets Vietnamese in both. A test draws every Vietnamese letter with every
tone mark, in both cases and both families, and fails when a glyph falls back to
another font. Uppercase appears only inside the seal.

| File in `assets/fonts/`     | Upstream at the [font catalog](../fonts.md#version-2-catalog) commit | Weights    | Licence                                                       |
| --------------------------- | -------------------------------------------------------------------- | ---------- | ------------------------------------------------------------- |
| `PlusJakartaSans[wght].ttf` | `tokotype/PlusJakartaSans`, `fonts/variable/`, catalog row 7         | 200 to 800 | OFL-1.1, Copyright 2020 The Plus Jakarta Sans Project Authors |
| `BeVietnamPro[wght].ttf`    | `bettergui/BeVietnamPro`, `fonts/variable/`, catalog row 1           | 100 to 900 | OFL-1.1, Copyright 2021 The Be Vietnam Pro Project Authors    |

The files are the unmodified upstream variable fonts with the catalog's SHA-256
hashes, so no renaming rule applies; neither has a reserved font name. Each
ships with its `OFL.txt`, and both licences appear in Licences and about. The
[licence gate](../fonts.md#license-gate) allows bundling and redistribution with
the app. The app downloads no font.

| `TextTheme` slot                                   | Web token    | Size / line height | Weight | Tracking | Use                                   |
| -------------------------------------------------- | ------------ | ------------------ | ------ | -------- | ------------------------------------- |
| `displayLarge`, `displayMedium`, `displaySmall`    | `--text-2xl` | 32 / 1.3           | 800    | -0.64    | Start statement                       |
| `headlineLarge`, `headlineMedium`, `headlineSmall` | `--text-xl`  | 24 / 1.35          | 800    | -0.24    | Root screen titles                    |
| `titleLarge`                                       | `--text-lg`  | 20 / 1.4           | 700    | 0        | Dialog, sheet and group titles        |
| `titleMedium`                                      | `--text-md`  | 16 / 1.5           | 700    | 0        | App bar title, row and card titles    |
| `titleSmall`, `labelLarge`                         | `--text-sm`  | 14 / 1.5           | 700    | 0        | Buttons, selected tab, group headings |
| `bodyLarge`                                        | `--text-md`  | 16 / 1.5           | 500    | 0        | Body, field text, rich text           |
| `bodyMedium`                                       | `--text-sm`  | 14 / 1.5           | 500    | 0        | Secondary lines, hints, banners       |
| `labelMedium`                                      | `--text-sm`  | 14 / 1.5           | 600    | 0        | Field labels, links standing alone    |
| `bodySmall`                                        | `--text-xs`  | 12 / 1.5           | 500    | 0        | Captions, times                       |
| `labelSmall`                                       | `--text-xs`  | 12 / 1.5           | 600    | 0        | Bottom bar labels, tags, counts       |

- Each style sets `fontWeight` and the matching `FontVariation('wght', n)`, and
  `leadingDistribution: TextLeadingDistribution.even`.
- Body and field text is 16, not the web's 15, because a phone is read at arm's
  length and both platforms set body text at 16 or 17.
- Stacked Vietnamese marks are tall: at weight 800 the tallest capital rises
  1.294 em above the baseline. Headings keep a line height of 1.3 or more, and
  every truncated or clamped text uses `ClampedText`
  ([components](mobile-app-components.md#components)), which gives the first
  line 0.3 em of room so a mark is never cut.
- With the system's bold text setting on (`MediaQuery.boldTextOf`), weights 500
  and 600 become 700, and 700 becomes 800.

## Accessibility

- **Touch targets.** Every control has a target of at least 48 by 48 dp, which
  also meets the 44 pt iOS size, with 8 dp between neighbors. A small visible
  control, such as a 20 dp seal tile or a 24 dp icon, grows its target, not its
  drawing.
- **Text size.** Text follows the system setting up to 2.0 times, clamped once
  above every route; bottom bar labels, app bar titles and buttons, and icons
  that carry meaning stop at 1.5. From 1.3 a row stacks its trailing mark under
  its text, buttons stack full width with the primary first, a segmented control
  stacks when a label would wrap, and a prefix sits above its field. Nothing
  truncates a field's value.
- **Names.** Every icon-only control takes its name from the
  [copy pages](mobile-app-copy.md). A name never includes the control's type. A
  list row is one node: title, secondary lines, then state, with Move up and
  Move down as custom actions. A decorative icon is excluded. The screen title
  and each group title are headers.
- **Focus order.** Back, title, app bar actions, banners, content from top to
  bottom, bottom action bar, bottom bar. A new screen puts focus on its title; a
  sheet or dialog on its title, then on Cancel for a destructive question;
  closing one returns focus to its opener. A refused form moves focus to its
  first field in error; `editorCheckFields` names a refused queued edit on every
  resume screen.
- **Announcements.** Save state is announced politely only when it turns to Not
  saved, retrying or Save failed, and when it returns to Saved after one of
  those. Offline and back online, a new conflict, and each list result (deleted,
  accepted, copied) are polite. A result banner is a live region, announced when
  it appears.
- **Language.** Resume content carries the resume's language
  (`TextSpan.locale`), so the screen reader reads an English resume with an
  English voice inside a Vietnamese interface.
- **Preview.** Each page is named `previewPage` and hints at the text in Edit.
- **Color.** State never depends on hue: a mark, an icon or a word carries it. A
  link in a sentence is underlined.
- Widget tests run `androidTapTargetGuideline`, `iOSTapTargetGuideline`,
  `labeledTapTargetGuideline` and `textContrastGuideline` on every screen.

## Results and blocked buttons

The answer to a button in the bottom bar is a `StatusBanner` with Close above
that bar, or focus on the refused field; a finished publish scrolls to the seal
at the top. An answer to a row or a card is a snackbar, or sits on the card. A
button that cannot be pressed shows its reason above it. While the keyboard
would leave a form under 160 dp, times the text size, the bottom bar hides, then
the banner; under 120 dp the app bar does too.

## System back and gestures

- Back is the app bar button, the iOS edge swipe, and the Android back gesture
  or button. Android declares `android:enableOnBackInvokedCallback="true"`, so
  the predictive back preview works.
- Back leaves a screen at once and never asks: an unsent edit stays in the
  queue, and a track's text stays as a draft. On Text it first commits the text,
  and asks only when that text could not be saved. Nothing else blocks Back but
  a request in flight. A screen opened from another tab goes back to it.
- Order: Back closes the keyboard, then a sheet or dialog, then the screen. On
  Android, Back at the root of Projects, Tracks or Settings returns to Resumes,
  and Back on Resumes leaves the app.
- Every gesture has a visible control, and no zoom, pan or crop sits inside a
  scrolling page. Reordering is a drag on the handle, or the row's More menu. A
  preview page opens full screen, where pinch, double tap and buttons zoom from
  fit to 4 times; its content is also in Edit. Lists refresh by pull, and each
  failed read has Try again.
- A sheet closes by drag, by a tap on the scrim, or by its Close button.
- No row deletes by swipe; destructive actions live in the row's menu and ask.

## Public effects

A published resume shows its public mark and link on the Resume screen at all
times, with `statePublicNote`. Beyond that standing mark:

| Action on a published resume                               | Confirmation                                                                              |
| ---------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| Edit a field, reorder, hide, show, add                     | None. The save is public at once, as on the web, and History can restore                  |
| Delete an entry or a section                               | The delete dialog adds `entryDeletePublic` or `sectionDeletePublic` with the link         |
| Upload or replace the photo                                | None; `photoPublicNote` shows under the photo before the picker opens                     |
| Delete the photo                                           | The delete dialog adds `photoDeletePublic`                                                |
| Publish, or update publish settings                        | Switches on Publish are staged. The summary above the button states the result; one press |
| Change the address of a live resume                        | Dialog `publishAddressTitle` naming the old and new link, then recent sign-in             |
| Unpublish                                                  | Dialog `publishUnpublishTitle` naming the link, then recent sign-in when the server asks  |
| Turn review off                                            | Staged on Publish; `publishReviewOffWarning` shows under the switch. No recent sign-in    |
| Delete the resume                                          | The delete dialog adds `listDeletePublic` and keeps the typed `DELETE`; recent sign-in    |
| Restore a version                                          | The restore dialog names the link, as the [history spec](resume-history.md#restore) says  |
| Accept one proposed change                                 | None; `proposalsPublicNote` stands at the top of the screen                               |
| Accept all changes of one assistant                        | Dialog `proposalsAcceptAllTitle` with `proposalsAcceptAllPublic`                          |
| Accept a proposed change to a library project              | None; the card states `projectProposalsPublicEffect` and `projectProposalsNoUndo`         |
| Accept a proposed address change of a project              | The card shows the old and new address; recent sign-in                                    |
| Accept a proposed deletion of a project                    | The Delete project dialog, then recent sign-in                                            |
| Add a library project that another published resume shows  | The [privacy question](projects.md#in-the-project-screens), unchanged                     |
| Refresh an entry from the library                          | The refresh question adds `entryRefreshPublic`                                            |
| Edit a library project shown on published resumes          | None per save; `projectPublicNote` names those resumes at the top of Project              |
| Delete such a project                                      | The delete dialog names the resumes and adds `projectProposalsDeletePages`                |
| Add a track entry's text or technologies to such a project | None; `trackAddPublic` shows in Add to a project before the button is pressed             |

- A dialog reads the publish state when it renders, not when the screen loaded.
- Focus starts on Cancel. The confirming button names the act and is the
  destructive outline for a removal; the seal fill belongs to Publish alone.
- An assistant never reaches any of these: only the owner's session can.
- Reject, Dismiss and every track write change nothing public and never ask.

## Dependencies and order

- Proposed changes, the review switch and Tracks ship in the app but stay hidden
  until `GET /capabilities` offers `changeReview` and `tracks`, so no screen
  waits on a server release. A project's proposals also need the release that
  carries the [project proposal contract](../project-proposal-contract.md).
- A build the server no longer supports shows Update required and nothing else.
- Limits such as three resumes, 30 projects and 16 contact details are the
  server's; the app shows the refusal copy and never enforces a second rule.

## Decisions

Made under the owner's instruction of 2026-12-25 to decide and continue.

1. One Material 3 widget set on both platforms, themed with the web tokens. Two
   widget sets would double the states to test and split the identity.
2. The app has a Theme setting, as the [route table](../mobile-app.md#screens)
   lists, although the Human Interface Guidelines advise against an app-specific
   appearance setting. Match device is the default, so the app respects the
   system choice unless the person changes it.
3. No floating action button and no swipe to delete: one layout on both
   platforms, and every destructive action asks.
4. Field edits on a published resume do not ask each time. That equals the web
   editor; the standing public mark and History carry the risk.
5. Proposed changes follow the web panel: one group per assistant, Accept
   without a dialog, Accept all and Reject all with one. The app adds one rule:
   it never accepts a change it cannot show, so a style value or a heading icon
   is reviewed on the web and can only be rejected here.
6. A project saves like a resume field, on commit, with no Save button and no
   leave prompt, because Back never asks in the app.
7. Tracks follow the [tracks design](../tracks.md) field for field. They save
   with a Save button; what is typed is a
   [draft on the device](../mobile-sync.md#track-drafts), so Back never asks.
8. A track link opens in the system browser from the Track form, where its full
   address is on screen. It is the one address from content the app opens, and
   it stays text in the list, since an assistant can write an entry.
9. Changing a project's address and deleting a project stay in the app, behind
   recent sign-in, as the web requires for both.
10. The fonts ship as the unmodified upstream files, not as subsets. A subset is
    a modified font under the licence and needs its own build step.
11. The language setting offers Tiếng Việt and English only. The first start
    follows the device, as [mobile app](../mobile-app.md#languages) says, and
    the system's own per-app language setting is not a second control.
12. Every string is spelled out on the [copy pages](mobile-app-copy.md), also
    the ones the web shares, so the ARB files are built from this spec alone.

## Sources

- Apple Human Interface Guidelines:
  [accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility)
  (44 by 44 pt controls, text enlargement to 200 percent, Reduce Motion),
  [typography](https://developer.apple.com/design/human-interface-guidelines/typography)
  (11 pt minimum, custom fonts follow Bold Text),
  [tab bars](https://developer.apple.com/design/human-interface-guidelines/tab-bars),
  [sheets](https://developer.apple.com/design/human-interface-guidelines/sheets),
  [alerts](https://developer.apple.com/design/human-interface-guidelines/alerts),
  [activity views](https://developer.apple.com/design/human-interface-guidelines/activity-views),
  [dark mode](https://developer.apple.com/design/human-interface-guidelines/dark-mode),
  [VoiceOver](https://developer.apple.com/design/human-interface-guidelines/voiceover),
  [managing accounts](https://developer.apple.com/design/human-interface-guidelines/managing-accounts).
- Android:
  [48 dp touch targets](https://developer.android.com/guide/topics/ui/accessibility/apps),
  [navigation bar](https://developer.android.com/develop/ui/compose/components/navigation-bar)
  (three to five destinations, compact windows),
  [predictive back](https://developer.android.com/guide/navigation/custom-back/predictive-back-gesture),
  [Sharesheet](https://developer.android.com/develop/ui/compose/sharing/send).
- Flutter:
  [accessible design](https://docs.flutter.dev/ui/accessibility/ui-design-and-styling),
  [accessibility testing](https://docs.flutter.dev/ui/accessibility/accessibility-testing),
  [assistive technologies](https://docs.flutter.dev/ui/accessibility/assistive-technologies),
  [predictive back and `PopScope`](https://docs.flutter.dev/platform-integration/android/predictive-back),
  [custom fonts](https://docs.flutter.dev/cookbook/design/fonts),
  [typography](https://docs.flutter.dev/ui/design/text/typography),
  [internationalization](https://docs.flutter.dev/ui/internationalization),
  [the `material_ui` package](https://docs.flutter.dev/ui).
- Fonts:
  [SIL Open Font License 1.1](https://openfontlicense.org/open-font-license-official-text/).
- Needs verification: the Material 3 pages at `m3.material.io` could not be read
  by the tools used; the Android pages above restate their rules.
