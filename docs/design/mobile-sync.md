# Mobile saving, realtime and offline

Status: Accepted (2026-12-25). Part of the [mobile app](mobile-app.md).
[Realtime](realtime.md) owns the save, retry, conflict and refresh rules, and
[numeric budgets](budgets.md) their numbers. This page says how the app applies
them and what differs because a phone suspends and kills apps.

## Same rules

The Dart queue is a port of `apps/web/app/editor`, module for module: commands,
coalescing, attempts, reconcile, conflicts, retry and the read barrier. It keeps
these properties:

1. One granular mutation is in flight per resume. Later value edits to the same
   target coalesce; structure edits keep their order.
2. An attempt freezes its `Idempotency-Key`, `If-Match` and body bytes before
   its first dispatch, and every resend is identical.
3. An unknown outcome gets one quick replay, then the backoff in budgets, at
   least `Retry-After`, until 23 hours after its first dispatch. After that the
   app reads the resume and reconciles instead of resending.
4. A `412` compares the newer value with the value the edit started from and the
   value it wants: already equal drops the write, unchanged rebases it with a
   new key, and anything else is a conflict the owner resolves. Rebases stop at
   the budget limit.
5. A complete read clears the read barrier before any queued edit is sent.
6. A lost session holds the queue. Signing in to the same account releases it.

Projects use the same attempt and conflict rules on the project revision. The
project write is a complete document, so a conflict compares field by field and
sends one merged document.

## The journal

A web page that closes loses its queue after a warning. A phone app gets no such
warning, so the queue is written to disk.

Each resume with unsent work has one journal file:

| Field      | Content                                                                                         |
| ---------- | ----------------------------------------------------------------------------------------------- |
| `version`  | Journal format; an unknown version is not read                                                  |
| `account`  | The account ID the work belongs to                                                              |
| `resume`   | Resume ID, schema version, and the last complete resume read, which is the base for reconcile   |
| `commands` | Queued commands in order, each with its base value, its intended value and the time it was made |
| `attempt`  | The frozen in-flight attempt: key, `If-Match`, body, first dispatch time                        |
| `conflict` | The held conflict, if any                                                                       |

- A command is on disk before the save state says Unsaved, and an attempt before
  its request is sent. Writes go to a temporary file, are flushed, and replace
  the old file by rename.
- At start, a journal for the signed-in account is loaded, a stored attempt is
  replayed as an unknown outcome, and the rest follows. An attempt past its 23
  hours is reconciled by a read.
- A journal for another account is never sent. Signing in to a different account
  says that unsent changes from the earlier account will be deleted, and asks.
- Discard, a confirmed sign-out, and account deletion remove it.
- A journal whose resume now answers `404` is offered as text to copy, then
  removed.
- A journal that cannot be parsed is set aside, the owner is told, and the app
  reads the resume afresh. It is never partly applied.
- One journal is at most 4 MiB, room for the base document, a frozen body and
  queued values. When it is full, editing pauses until something saves.

Commands whose loss or replay a person would not expect are not journaled: photo
upload, publish, restore, history deletion, proposal decisions, resume creation
and deletion, and project deletion. They need a connection, show their own
progress, and keep their key in memory so Try again replays the same request
while the app runs. After a restart the app reads the state instead of
resending.

## Track drafts

A track saves with a button, so its text is not a queued edit. One file per
entry holds a draft: the format version, the account, the form's content, the
stored entry it started from, and, once Save is pressed, an idempotency key and
the time of the first send.

- The form writes its draft one second after typing stops, when the app loses
  focus and when the screen closes. Opening the entry, or New entry, restores it
  and offers Discard draft.
- Save records the draft with its key before it sends, online or not. An unknown
  or busy answer keeps it queued; the app resends with the same key on its
  backoff, on reconnect, on return to the foreground and at start.
- An edit always carries the revision it started from, so an entry changed
  elsewhere is never overwritten. That answer, a deleted project, a full diary
  or a refused field stops the draft for the person to review. An entry deleted
  elsewhere leaves its text as a draft of a new one.
- A create first sent 23 hours ago or more is not resent, because the server may
  have forgotten its key; it waits for review.
- Tracks lists drafts and queued entries under their own heading. Sign-out,
  another account and account deletion count them, warn and remove them, as they
  do journals.

## Offline

| Available without a connection                               | Needs a connection                                        |
| ------------------------------------------------------------ | --------------------------------------------------------- |
| The resume list, projects and resumes opened on this device  | A resume never opened here                                |
| Editing those resumes' content and order, and those projects | Creating, deleting, publishing, photo, restore, proposals |
| The last PDF of a resume while the app keeps it              | A PDF of newer edits, history, views, sharing a new PDF   |
| Copying the public link                                      | Sign in, recent sign-in, devices, account deletion        |
| Writing a track, kept as a draft until it is sent            | Reading, searching and deleting tracks                    |

The app does not ask the system whether it is online, since a captive network
answers yes. A transport failure marks the app offline, shows one quiet line,
and starts the refresh ladder; a successful response clears it. A control that
needs a connection stays visible and explains itself when pressed.

A queued offline edit follows the same rules when the connection returns, so an
edit made elsewhere meanwhile is a rebase or a conflict, never an overwrite. No
work runs in the background: the app sends when it is open, and a screen with
unsent work says so.

## Realtime

One `GET /events` stream runs while the app is in the foreground and signed in,
with the bearer header. It follows the
[refresh ladder](realtime.md#refresh-ladder) with 30-second conditional polling
as the fallback; the third rung, for a document version the app cannot read, is
the Update required screen.

- On leaving the foreground the app gives the queue up to 5 seconds of the time
  the system still allows, then closes the stream.
- On returning it refreshes the token if needed, reads the visible resume and
  the list unconditionally, then opens the stream.
- A frame for a resume with a write in flight does not replace edited text. The
  read is adopted for untouched values, and the queue reconciles the rest.
- A field with focus keeps its text and cursor. A newer server value for it
  appears after the field commits, through reconcile.

There is no push notification: it would need a provider account, a device token
on the server and a message route through a third party.

## Local storage

| Data                                 | Place                                                                                         | Removed                                            |
| ------------------------------------ | --------------------------------------------------------------------------------------------- | -------------------------------------------------- |
| Access and refresh token, session ID | iOS Keychain, `unlocked_this_device`, not synchronized; Android, AES-GCM under a Keystore key | Sign out, session loss confirmed by the server     |
| Journal                              | Application support directory                                                                 | When empty, and on every removal below             |
| Track drafts                         | Application support directory                                                                 | When sent or discarded, and on every removal below |
| Cached list, resumes, projects       | Application support directory, at most 16 MiB, least recently used first                      | Sign out, account change, account deletion         |
| PDFs and the shared file             | Temporary directory                                                                           | Start, sign out, and when a newer PDF is adopted   |
| Language and theme                   | A settings file                                                                               | Uninstall                                          |

- iOS sets complete data protection as the default for the app's files, and the
  app delegate excludes its directory from backup. Android disables cloud backup
  and device transfer. No resume text or token leaves the phone in a backup.
- The Keychain can outlive an uninstall. A first start, recognized by a missing
  install marker file, deletes the app's Keychain entries before reading them.
- A Keystore error or an unreadable token entry deletes the entry and asks for
  sign-in. The journal stays, so no edit is lost.
- A session that ended keeps the journal and cache until the owner signs in or
  chooses Sign out, but the app shows neither until the same account is back.
  The device lock protects them meanwhile, as it protects a browser profile.
- The app hides its content in the system's app switcher.

Sign out with unsent work says how many resumes have it and offers to stay.
Signing out offline removes local data at once; the server session then ends by
its own expiry or from the device list, and the app says so.

## Versions

Each request carries `X-Resume-Schema-Version`. The app reads and writes only
the document version it was generated from. When the server stops accepting that
version, or `nativeApp.minimumBuild` in `GET /capabilities` is above this build,
the app shows Update required and offers to copy unsent text from the journal.
Before application v1.0.0 a server release may do this at any time
([ADR 0004](../adr/0004-resume-document-contract.md)). The store release that
supports a new document version is approved before the server release that needs
it.

## Tests

- The web queue's cases for coalescing, replay, rebase, conflict, barrier and
  retry run against the Dart queue from shared JSON fixtures in
  `apps/web/test/editor/fixtures/queue/`, read by both suites.
- A kill at each point between queueing and settling, then a restart, sends each
  edit once by effect: the fake server counts applied writes per key.
- A stored attempt at 22 hours 59 minutes replays; at 23 hours it reads first.
- Another account's journal is never sent. Sign out leaves no journal, cache,
  PDF or token.
- A track draft survives a kill, is sent once by effect, and is never sent past
  23 hours, for another account, or over a newer revision.
- A truncated journal, a full disk and an unknown format version each lead to
  the stated message and no request.
