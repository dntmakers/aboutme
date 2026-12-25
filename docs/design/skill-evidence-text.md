# Skill evidence text

The exact text of the files that [skill evidence](skill-evidence.md) commits:
the alias file its [terms](skill-evidence.md#terms) use, and the two guide files
per language under the assembly rules of the
[guide registry](assistant-review.md#text-assembly). The files are the source,
and this page links to them.

## `aliases.txt`

`apps/server/internal/skillevidence/aliases.txt`, embedded in the server.

| Rule    | Value                                                                                                             |
| ------- | ----------------------------------------------------------------------------------------------------------------- |
| Form    | UTF-8, one line feed after each line, no blank line and no comment                                                |
| Line 1  | `version N`, a whole number that every change to the file raises by one                                           |
| Lines   | `key = variant \| variant`, or `key =` for a key with no variant                                                  |
| Names   | A key or variant is 1 to 40 characters, lower-case NFKC with single spaces                                        |
| Closed  | No name holds `=`, a round bracket, or a character that [splits](skill-evidence.md#terms) a skill name            |
| Unique  | A name appears once in the file, so no variant is also a key and no chain exists                                  |
| Order   | Lines by key and variants within a line, both in byte order                                                       |
| Size    | At most 500 keys and 2,000 variants                                                                               |
| Failure | The loader checks every rule at start; a file that breaks one stops the server, and a unit test fails before that |

A change follows the [alias rule](skill-evidence.md#terms): same technology,
another spelling. `iso 9001` and the other keys that end in a number are there
so the version step leaves them whole.

The file is the source:
[aliases.txt](../../apps/server/internal/skillevidence/aliases.txt).

## `plan_career_path.en.md`

Text:
[`plan_career_path.en.md`](../../apps/server/internal/assistantguide/text/plan_career_path.en.md).

## `plan_career_path.vi.md`

Text:
[`plan_career_path.vi.md`](../../apps/server/internal/assistantguide/text/plan_career_path.vi.md).

## `practice_interview.en.md`

Text:
[`practice_interview.en.md`](../../apps/server/internal/assistantguide/text/practice_interview.en.md).

## `practice_interview.vi.md`

Text:
[`practice_interview.vi.md`](../../apps/server/internal/assistantguide/text/practice_interview.vi.md).
