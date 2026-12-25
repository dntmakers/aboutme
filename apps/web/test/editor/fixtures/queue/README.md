# Queue fixtures

The web queue and the app's Dart queue run the same cases from these files. The
web reads them in `apps/web/test/editor/queue-fixtures.test.ts`, the app in
`apps/mobile/test/editing/shared_queue_test.dart`.

Each file has one `start` document and a list of `cases`. A case is a list of
steps, and each step has one key:

| Step      | Meaning                                                                                                                   |
| --------- | ------------------------------------------------------------------------------------------------------------------------- |
| `edit`    | The person makes this edit. The value is an edit intent, which both queues spell the same way.                            |
| `pass`    | This many milliseconds go by.                                                                                             |
| `answers` | The server answers the next writes this way, in order. `change` in an answer is another device's edit just before it.     |
| `reads`   | The next reads fail, one for each item.                                                                                   |
| `change`  | Another device saves these values. `null` for an entry deletes it.                                                        |
| `offline` | `true` loses every request until `false`.                                                                                 |
| `retry`   | The person retries the write that is held.                                                                                |
| `choose`  | The person takes the `latest` value of the first conflict, or keeps `mine`.                                               |
| `signIn`  | The `same` or an `other` account signs in.                                                                                |
| `restart` | The page reloads, or the app is killed and opened again.                                                                  |
| `check`   | What holds now. A key that is not listed is not checked. `only` limits the check to `app` or `web` where the two differ.  |

Answers are `normal`, `lost` (saved, but the answer never arrives),
`unreachable` (never saved), `serverError`, `rateLimited`, `invalid`,
`sessionLost` and `keyReused`.

Checks are `state`, `queued`, `conflicts`, `alert`, the `shown` and `server`
values, and for all writes since the case began: their number (`sent`), the
number of different `keys`, the revisions in `ifMatch`, the `gaps` between them
in milliseconds, and the `log` of reads and writes.
