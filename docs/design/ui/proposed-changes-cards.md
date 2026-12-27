# Proposed change cards

How a change card in the [Proposed changes panel](proposed-changes.md) names
what changes and sets the current value beside the proposed one. The
[change review design](../change-review.md#proposals-and-parts) owns what a part
is; the same forms show a library proposal in the
[project editor](proposed-changes-surfaces.md#project-editor). Copy keys are in
[copy](proposed-changes-copy.md).

## Titles

A card's title names the place, not the act; each part's heading names the act.
The first rule that fits gives the title:

| Parts of the change                                         | Title                                                                      |
| ----------------------------------------------------------- | -------------------------------------------------------------------------- |
| Every part belongs to one entry that exists                 | `titleEntry(section, entry)`: the section's name, “ › ”, the entry's title |
| Every part belongs to one section: entries, order, settings | The section's name as the outline shows it                                 |
| Sections added, deleted or moved                            | `editorShell.structure`                                                    |
| Resume title or language                                    | `titleMetadata`                                                            |
| Name, headline or contact details                           | `editorShell.personalDetails`                                              |
| Customization paths                                         | `editorShell.design`                                                       |
| Photo crop or photo removal                                 | `editorShell.photo`                                                        |
| Anything else                                               | `titleSeveral`                                                             |

A title uses the words of the field it stands over: the resume's title is “Tên
CV”, because “Tiêu đề” is the headline.

An entry's title is the text the inspector's entry card shows for it, or
`entryUntitled`. Section and entry names are resume text: they render as text in
the resume's language and are never translated.

## Forms

A card shows up to six parts, then `moreParts(n)` for the rest. Each part has a
heading at 14 px weight 600 and one of these forms. Field labels come from the
catalogs the editor's forms already use (`editorFields`, `editorControls`,
`editorSections`), so a part reads as its field does.

| Kind of change                                                                   | Part heading                           | Current                                                                           | Proposed                                                                                                                                                       |
| -------------------------------------------------------------------------------- | -------------------------------------- | --------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Plain field: title, name, headline, job title, employer, city, issuer, link text | The field's label                      | Block with the text, or `empty`                                                   | Block with the text and [word marks](#marks), or `empty`                                                                                                       |
| Short value: date or date range, level, language, hidden, icon, link address     | The field's label                      | Short row, left of the arrow                                                      | Short row, right of the arrow                                                                                                                                  |
| Rich text: description, profile text, skill notes                                | The field's label                      | Block with sanitized text                                                         | Block with sanitized text and [block marks](#marks)                                                                                                            |
| Contact details                                                                  | `editorFields.personal.contactDetails` | Rows of type, value and label                                                     | Rows with a mark on each added or changed row, as `ins`; removed rows are struck `del` in Current; a changed row also names its display form when that differs |
| Library link removed or set without a pin                                        | `entryCard.libraryMark`                | Short row, `projectIsLinked` or `projectNotLinked`                                | Short row                                                                                                                                                      |
| Inserted entry                                                                   | `newEntry` and the entry's title       | None                                                                              | The whole entry as a field list, then `position(n, total)`                                                                                                     |
| Deleted entry                                                                    | `deletedEntry` and the entry's title   | The whole entry as a field list, closed                                           | None; `deleteEntryNote` in its place                                                                                                                           |
| Reordering                                                                       | `editorControls.entryOrder`            | Numbered entry titles                                                             | Numbered entry titles; a moved row ends with `movedFrom(n)` and carries the changed-block bar                                                                  |
| Section setting: name, heading icon                                              | The control's label                    | Short row                                                                         | Short row                                                                                                                                                      |
| Inserted section                                                                 | `newSection` and its name              | None                                                                              | Type, column and position, then its entries as closed field lists under `sectionEntries(n)`                                                                    |
| Deleted section                                                                  | `deletedSection` and its name          | Type, then its entries as closed field lists                                      | None; `deleteSectionNote(n)` in its place                                                                                                                      |
| Section placement                                                                | `placement`                            | Main column and side column as numbered name lists                                | The same two lists; a moved section ends with `movedFrom` naming its old column and place                                                                      |
| Style: any customization path                                                    | `editorControls.customization[path]`   | Short row                                                                         | Short row                                                                                                                                                      |
| Photo crop                                                                       | `photoCrop`                            | The photo under its current crop, or `noCrop`                                     | The same photo under the proposed crop, or `noCrop`                                                                                                            |
| Photo removal                                                                    | `photoDelete`                          | The photo under its current crop                                                  | A dashed empty frame reading `noPhoto`, then `photoDeleteNote`                                                                                                 |
| Project link                                                                     | `projectLink(name)`                    | None                                                                              | The new entry as a field list, `position`, then the [project content](#project-content)                                                                        |
| Project refresh                                                                  | `projectRefresh(name)`                 | The entry's title, subtitle, link, dates, description, each in its own form above | The same fields from the library, then `projectRefreshNote` and the [project content](#project-content)                                                        |

- **Blocks.** 10 px radius, 10 by 12 px padding, 14/1.5 text, each under its
  label `current` or `proposed` at 12 px weight 600 in `--muted-foreground`.
  Current is `--surface-mist` with a transparent 1 px border; Proposed is
  `--background` with a 1 px `--input` border. A value with no content reads
  `empty` in muted text.
- **Short rows.** One line that may wrap: the current value in
  `--muted-foreground`, a 14 px `ArrowRight` icon read as `becomes`, then the
  proposed value at weight 600. An absent value reads `default` for a style and
  `empty` otherwise. A color shows a 16 px circle with a 1 px `--input` border
  before its hex text. Enumerated values, units and margins read as the Design
  panel shows them. Hidden reads `shown` or `hidden`. An icon shows the 16 px
  icon and its label. A date reads in the resume's own date format and language.
- **Field lists.** A `dl` of label and value for each field with content, in the
  form's order; rich text is sanitized, a hidden entry starts with the `hidden`
  tag, and a library-linked entry names its project. Closed, a list shows the
  entry's title and `entryDetails`, which hides while it is open; a card with
  one inserted entry opens it.
- **Order with inserts.** When an entry-order part differs from the current
  order only by the entries this change inserts or deletes, the card shows no
  order comparison; `position` on the inserted entry says it.
- **Photo.** Thumbnails are 96 px squares, 80 px below 42 rem, with a 10 px
  radius and a 1 px `--border` edge, built from the editor's own photo read.
  While that read is loading the frames show skeletons; when it is unavailable
  the frames are dashed and `photoUnavailable` reads under them, or
  `photoLoadFailed` on a removal or a stale card, where no crop would change.
  The proposal holds no photo and never loads one.

### Project content

A project link or refresh pins the library project at one revision
([change review](../change-review.md#proposals-and-parts)). Under the entry, the
`projectContent` disclosure, closed, shows what the project page shows at that
revision, in the language the page would use for this resume: name, role, dates,
technology tags, summary, outcome, description, and the repository and demo
addresses as text. `projectPinned(time)` reads above it. Notes follow:

- `projectLinkPublic` when the resume is public;
- the two [privacy sentences](projects.md#in-the-project-screens)
  (`projects.sharedPublic`, `projects.sharedReader`) in a `--surface-mist` note
  with a 10 px radius when the resume is public and another public resume of the
  account already shows the project. The card is where the owner makes that
  choice, so no second question follows Accept. The note waits for the answer
  about the other resumes, so it never flashes on a card it does not concern;
  Accept waits for it too, with `projectChecking` under the buttons. An answer
  that fails counts as shown. A card with more than six parts opens them all
  when a hidden one holds this note.

A stale card leaves both notes and `projectRefreshNote` out, since it cannot be
accepted.

A project the library no longer holds, or holds at another revision, makes the
change stale.

## Marks

Marks show where the proposed value differs. They are shapes, not colors:

| Mark          | Where                    | Look                                                                                                                                          |
| ------------- | ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| Added words   | `ins` in Proposed        | `--accent` fill with a 2 px radius and a 2 px `--foreground` underline, 3 px below the text                                                   |
| Removed words | `del` in Current         | A 1 px strike and `--muted-foreground` text                                                                                                   |
| Changed block | Proposed, rich text      | A 3 px `--foreground` bar, 9 px from the text and 12 px inside the box; every line of a marked text moves 12 px in, so the lines stay aligned |
| Removed block | Current, rich text       | A 3 px `--control` bar at the block's start edge, 9 px from the text                                                                          |
| Added row     | Lists and contact rows   | The changed-block bar                                                                                                                         |
| Added tag     | Technologies in Proposed | The added-words mark on the tag's text; no bar, which would bend into a bracket on a round tag                                                |

- Plain fields compare by word. Words split on white space, so a Vietnamese
  syllable with its tone marks stays whole.
- Rich text compares by block: each paragraph and each list item. A block is
  changed when its text, its inline formatting or a link address differs, and
  added or removed when it has no partner. Words inside a block are not marked.
- Marks are computed in the browser from the two values the card already holds,
  with no new dependency. They stop past 800 words in the two values together,
  or 200 blocks; the blocks then show without marks and `marksSkipped` reads
  under the pair.
- Every comparison ends with a visually hidden `markSummary`, `blockSummary` or,
  for contact details and technologies, `itemSummary`.
- In a numbered list the bar stands between the number and the name. A row that
  is new is an `ins`; a moved row says where it was.

## Long content

- A block taller than 240 px shows its first 240 px, cut by a `--border` bottom
  rule, with `showMore` under it; both blocks of a pair open and close together.
  `showMore` adds `marksBelow` when a mark ends below the cut. Nothing scrolls
  inside a card.
- Text wraps anywhere a long word or address needs it
  (`overflow-wrap: anywhere`). Names in titles and meta lines truncate under the
  0.3 em padding rule; the full text is the element's `title`.
- A card shows six parts and a group 20 cards before their “show more” buttons.
  Accept, Accept all and Reject all still act on the whole change or group.
- A proposal is at most 1 MiB of parts ([limits](../change-review.md#limits));
  the panel renders only the cards and parts that are shown, so a full proposal
  opens without a pause.

## Source

[Proposal sources](../proposal-sources.md#on-the-review-screen) owns the marks
for added content that names no source: the block inside the card, its data, its
copy and its accessibility. The card places it below the values and above the
actions, only when the change carries claims. `acceptAllUnsourced` in the Accept
all dialog counts the selected changes with a claim that has no source.

## Untrusted content

Everything on a card except its labels is an assistant's input
([security](../change-review.md#security)):

- Rich text passes `sanitizeRichText`, the sanitizer the editor and renderer
  use, before it reaches the page. The marks add only a fixed attribute to the
  sanitized result.
- A link inside a block is not a link here: it renders as underlined text
  followed by its address in muted text, so the owner reads where it goes and a
  changed address counts as a change. Link fields show their address as text.
- Display names, entry and section names, project names render as text in a
  `bdi`. No value picks a class, a URL, an icon outside the icon list, or a
  color outside a validated hex value; an invalid value reads as its raw text.
- The card loads nothing a proposal names: no image, font or address.
- A stale value may have a shape no current form fits. It is left out and the
  card says so with `stalePartUnreadable`, or reads `staleUnreadable` when
  nothing is left. It never shows as empty or as a raw object. A pending value
  that does not fit fails the whole list.

## Decisions

1. Titles name places and part headings name acts, because parts that share one
   merge into a single change ([changes](../change-review.md#changes)): two
   inserted entries and a reordered third can be one card.
2. Marks are an underline, a strike and a bar. The identity has no state colors
   ([rules](typography-and-tokens.md#rules)), and green and red would also read
   as the main action and the public seal.
3. Rich text is marked by block, not by word. Marking words inside nested
   formatting would need a second parser for sanitized markup; a block bar is
   exact and cheap.
4. Links are inert and show their address. A changed address under unchanged
   link text is the edit an owner is least likely to notice.
5. A stale card keeps the proposed text, closed, so the owner can still copy a
   sentence by hand before dismissing it.
6. The source marks live in the proposal sources design, so the card does not
   state their data or copy twice.
