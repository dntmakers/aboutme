# aboutme Knowledge pages

The layout and interface copy of the Knowledge index and article pages. The
[Knowledge design](../knowledge.md) owns routes, language, the content format,
the article list and SEO. Article text lives in the article modules, not here.
Part of the [visual design](../../../DESIGN.md).

Every value is a semantic token from
[typography and tokens](typography-and-tokens.md), so both pages hold in both
themes. The pages are server-rendered and need no script to read: every control
is a link.

## Navigation

- **Header.** The public link after Community reads “Cẩm nang” or “Guides” and
  goes to `/guide`, or to `/guide/en` when the interface is English. It replaces
  the “Kết nối AI” / “Connect AI” link and keeps its place and its widths: shown
  from 44 rem signed out and from 64 rem signed in; where the bar hides it, it
  is in the [menu](shell-and-editor.md#menu-button). It carries
  `aria-current="page"` on every path that starts with `/guide`, the MCP guide
  included. The shell copy key `guideMcp` becomes `guide`.
- **Create button.** Knowledge routes join the routes whose header button reads
  Create your resume.
- **Footer.** Knowledge pages end with the shared footer band. The footer gains
  “Cẩm nang” / “Guides” before the “Kết nối AI” / “Connect AI” link, which
  stays.
- **MCP guide.** `/guide/mcp` gains one link above its header block, “Cẩm nang”
  / “Guides”, to the index in the interface language, 14 px, weight 600, with a
  lucide `ChevronLeft` at 16 px (`aria-hidden`).
- **Language toggle.** On a Knowledge page the shell's toggle renders two links
  to the two addresses of the page, each with `hreflang` and `lang`, styled as
  the toggle's pills. The current one has `aria-current="page"` and the ink
  pill. Following one writes the locale cookie.

## Index

`/guide` and `/guide/en` render `KnowledgeIndex.vue` in
`main[data-testid="knowledge-index"]`: a 60 rem column, 16 px side padding, 32
px top and 64 px bottom padding, and a 32 px gap between blocks; from 42 rem, 24
px sides, 48 px top, 96 px bottom and a 40 px gap. These are the MCP guide's
values.

**Header band.** `header` on `--surface-blush` with `--radius-panel`, 32 px by
24 px padding, 48 px from 48 rem.

| Part | Vietnamese                                                                                                                          | English                                                                                                                        | Type                                                             |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------------------- |
| h1   | Cẩm nang cho người mới vào nghề                                                                                                     | Guides for starting out in tech                                                                                                | 32/1.3, 40 from 48 rem, weight 800, -0.02em                      |
| Lead | Cách viết CV IT ở Việt Nam, từ mục đầu tiên đến dự án có bằng chứng. Viết cho sinh viên mới ra trường và lập trình viên mới đi làm. | How to write a tech resume in Vietnam, from the first section to projects with proof. For new graduates and junior developers. | 16/1.6, `--muted-foreground`, at most 40 rem, 16 px under the h1 |

**Groups.** One `section[data-testid="knowledge-group-{group}"]` per group that
has a card, in manifest order, each named by its `h2` at 24/1.35, weight 800,
-0.01em.

| Group   | Vietnamese       | English           |
| ------- | ---------------- | ----------------- |
| `write` | Viết CV          | Write your resume |
| `start` | Mới vào nghề     | Starting out      |
| `grow`  | Tiến bộ mỗi ngày | Keep growing      |

**Cards.** A `ul` grid 16 px under the `h2`: one column, two from 42 rem, with a
16 px gap, 20 px from 42 rem. Each `li` holds `KnowledgeCard.vue`, one link
(`data-testid="knowledge-card-{slug}"`) that fills the card:

- `--card` ground, 1 px `--border`, `--radius-card`, 20 px padding, 28 px from
  42 rem; hover fills with `--accent`; focus shows a 2 px `--ring` with a 2 px
  offset. No image, icon or shadow.
- Title in an `h3`, 16/1.6, weight 700, `--foreground`.
- Summary, 15/1.5, `--muted-foreground`, 8 px under the title, clamped from 42
  rem to three lines with the
  [clamp padding rule](typography-and-tokens.md#type).
- Date line, 12/1.5, weight 500, `--muted-foreground`, 12 px under the summary:
  “Cập nhật 15/01/2027” or “Updated Jan 15, 2027”, in a `time` element.

The `grow` group ends with one fixed card for the MCP guide, to `/guide/mcp`,
with no date line:

|         | Vietnamese                                                                                                  | English                                                                                               |
| ------- | ----------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| Title   | Kết nối trợ lý AI của bạn                                                                                   | Connect your AI assistant                                                                             |
| Summary | Để Claude hoặc trợ lý khác đọc và sửa CV ngay trong tài khoản của bạn. Việc xuất bản vẫn do bạn quyết định. | Let Claude or another assistant read and edit the resumes in your account. Publishing stays with you. |

**Closing band.** A `section` on `--surface-mist` with `--radius-card`, 24 px
padding, 32 px from 42 rem: an `h2` at 20/1.4, weight 700, “Sẵn sàng viết CV?”
or “Ready to write your resume?”, then two 40 px buttons 16 px under it, a
`default` pill “Tạo CV của bạn” / “Create your resume” to `/app/resumes` and an
`outline` pill “Xem mẫu CV” / “See templates” to `/templates`. Below 640 px they
stack full width, primary first. A bare `/app/new` needs a template or a sample,
so the create button goes to the resume list.

The index has no loading, empty or error state: it is static, and a group
without a card is not rendered.

## Article

`/guide/{article}` and `/guide/en/{article}` render `KnowledgeArticle.vue` in
`main[data-testid="knowledge-article"]`: a 44 rem measure as on the legal pages,
16 px side padding, 48 px top and bottom; from 48 rem, 24 px sides and 64 px top
and bottom. Parts, in DOM order:

1. **Breadcrumb.** `nav` named “Đường dẫn” or “Breadcrumb”: the link “Cẩm nang”
   / “Guides” to the index, a `/` separator (`aria-hidden`), then the group name
   as text. 14/1.5, weight 600 for the link (underline on hover and focus),
   weight 500 and `--muted-foreground` for the rest.
2. **Title.** `h1[data-page-title]`, 32/1.3, weight 800, -0.02em, 12 px under
   the breadcrumb.
3. **Date.** “Cập nhật {date}” or “Updated {date}”, 14/1.5,
   `--muted-foreground`, 8 px under the title, in `time[datetime]`. The date is
   formatted in UTC as `dd/MM/yyyy` with `vi-VN` and `MMM d, yyyy` with `en-US`.
4. **Lead.** 16/1.6, `--muted-foreground`, 16 px under the date.
5. **Contents.** `KnowledgeToc.vue`, shown when the article has three or more
   sections: `nav[data-testid="knowledge-toc"]` named by its visible label
   “Trong bài này” or “In this article” (14/1.5, weight 600), on
   `--surface-mist` with a 10 px radius and 16 px padding, 24 px under the lead.
   Its `ol` lists one link per section in `--link`, 15/1.5, weight 600, 8 px
   apart, underlined on hover and focus. It does not stick.
6. **Sections.** Each `section` is named by its `h2`, 24/1.35, weight 800,
   -0.01em, with the section `id` and `scroll-margin-top: 16px`. A section sits
   40 px under the previous block with a 1 px `--border` rule above and 24 px of
   padding under the rule.
7. **Actions.** `KnowledgeActions.vue`.
8. **Sources.** `KnowledgeSources.vue`, when the article has any.
9. **More.** `KnowledgeMore.vue`.

### Blocks

`KnowledgeBlock.vue` renders one block. Blocks sit 12 px apart inside a section.

| Block       | Rendering                                                                                                                                                                                                |
| ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `paragraph` | `p`, 16/1.6                                                                                                                                                                                              |
| `list`      | `ul` with discs or `ol` with numbers, 20 px left padding, items 8 px apart, 16/1.6                                                                                                                       |
| `note`      | `aside` on `--surface-mist`, 10 px radius, 16 px padding; a lucide `Info` at 16 px in `--muted-foreground` (`aria-hidden`) and the label “Lưu ý” or “Note” at 12/1.5 weight 600, then the text at 15/1.5 |
| `example`   | `KnowledgeExample.vue`, below                                                                                                                                                                            |
| `table`     | `KnowledgeTable.vue`, below                                                                                                                                                                              |

Inline runs follow `GuideRichText.vue`: a link in a sentence is underlined in
`--link`, code is a `--muted` chip with `translate="no"`, and long words wrap
with `overflow-wrap: anywhere`.

**Example.** A `figure` with a 1 px `--border`, a 10 px radius and 12 px by 16
px padding. Its `figcaption` is a row with an 8 px gap holding the mark and the
label at 12/1.5, weight 600. The verdict is told by the mark's shape and the
label, never by color:

| Verdict | Mark                                                                                    | Vietnamese | English |
| ------- | --------------------------------------------------------------------------------------- | ---------- | ------- |
| `good`  | 20 px circle filled `--foreground` with a 12 px lucide `Check` in `--background`        | Nên viết   | Good    |
| `avoid` | 20 px circle with a 1.5 px `--foreground` edge and a 12 px lucide `X` in `--foreground` | Nên tránh  | Avoid   |

The example text follows 8 px under the caption in `--font-paper` at 15/1.6,
with `white-space: pre-line`. A note, when present, follows 8 px under it at
14/1.5 in `--muted-foreground`.

**Table.** Every article table has the same two forms and never scrolls
sideways.

- From 42 rem it is a full-width table. The `caption` is left-aligned, 14/1.5,
  weight 600, 8 px above it. Header cells are `th[scope="col"]` at 14/1.5,
  weight 600, with a 1 px `--border` rule below; body cells are 15/1.5; every
  cell has 10 px by 12 px padding and rows are separated by `--hairline`.
- Below 42 rem each row is a block under the caption, with 12 px above and below
  and the same rules between rows. Each cell is one line pair: the column name
  in a 6.5 rem column at 14 px in `--muted-foreground`, and 12 px to its right
  the text at 15 px. The first cell's text is weight 600, so it reads as the
  row's title. The header row is hidden, because every cell names its column. So
  all columns of one row are compared without scrolling.

### Closing parts

**Actions.** `section[data-testid="knowledge-actions"]` on `--surface-blush`
with `--radius-card`, 24 px padding, 32 px from 42 rem, 48 px under the last
section. An `h2` at 20/1.4, weight 700, “Làm ngay trên aboutme.vn” or “Try it on
aboutme.vn”, then the article's one or two actions as 40 px pills 16 px under
it: the first `default`, the second `outline`. Below 640 px they stack full
width.

**Sources.** `section[data-testid="knowledge-sources"]`, 40 px under the
actions: an `h2` at 20/1.4, weight 700, “Nguồn” or “Sources”, and a `ul` of
links at 15/1.5 with `rel="noopener noreferrer"`, underlined.

**More.** A `section` 40 px under the previous block: an `h2` at 20/1.4, weight
700, “Bài khác trong nhóm” or “More in this group”; a `ul` of up to five other
articles of the group in manifest order, as links at 16/1.6, weight 600; then
the link “Tất cả bài viết” / “All guides” to the index, 14/1.5, weight 600. All
are `--link`. The list is left out when the group has no other article; the
index link stays.

An unknown, reserved or unpublished article shows the existing error page.

## Copy

`apps/web/app/i18n/knowledge.ts` holds the chrome copy above with identical keys
in both languages: the index title and lead, the three group names, the MCP
card, the closing band, the breadcrumb name and link, the two date patterns, the
contents label, the note label, the two verdict labels, and the actions, sources
and more headings. Page titles are “Cẩm nang · aboutme.vn” and “Guides ·
aboutme.vn” on the index and `<article title> · aboutme.vn` on an article.

### Links from the product

`KnowledgeLink.vue` is one text link, 14/1.5, weight 600, in `--link`,
underlined on hover and focus, 44 px high under `pointer: coarse`. Its text is
the question the reader has at that place:

| Place                   | Vietnamese                                 | English                                   |
| ----------------------- | ------------------------------------------ | ----------------------------------------- |
| Create resume dialog    | Nên chọn tiếng Việt hay tiếng Anh?         | Should I choose Vietnamese or English?    |
| Template page, ATS tab  | Cách viết CV để ATS đọc được               | How to write a resume an ATS can read     |
| Language twin checklist | Thuật ngữ nào nên giữ tiếng Anh?           | Which terms stay in English?              |
| Projects list           | Cách viết dự án để người đọc kiểm tra được | How to write a project a reader can check |

## Responsive behavior

| Width         | Index                              | Article                                    |
| ------------- | ---------------------------------- | ------------------------------------------ |
| 320 to 639 px | One card column; buttons stack     | 16 px sides; tables stack                  |
| 640 to 671 px | One card column; buttons in a row  | Action pills in a row                      |
| 672 to 767 px | Two card columns (42 rem)          | Unchanged                                  |
| From 768 px   | Header band padding 48 px (48 rem) | 24 px sides, 64 px top and bottom (48 rem) |

Nothing overflows horizontally from 320 px in either language. Under
`pointer: coarse`, contents links, card links, list links and button pills are
at least 44 px high.

## Accessibility

- One `h1` a page; headings descend without a gap (`h1`, `h2`, `h3` on index
  cards).
- Landmarks: the shell's header and navigation, `main`, the breadcrumb and
  contents `nav` elements with distinct names, and the footer.
- Every interactive element is a link or a shadcn-vue button rendered as a link;
  keyboard order follows the DOM order above; focus is always visible.
- The page sets `html lang` from its address. English terms inside Vietnamese
  text carry no `lang` attribute; code runs carry `translate="no"`.
- A stacked table keeps its caption, and the column name comes before each
  cell's text in the DOM, so it is read with it.
- An example's verdict is in its caption text, so it is read before the example.
- No animation runs; reduced motion changes nothing.
- No serious or critical axe violation in light or dark theme.

## Components

| Component              | Role                                  |
| ---------------------- | ------------------------------------- |
| `KnowledgeIndex.vue`   | Index page body                       |
| `KnowledgeCard.vue`    | One article or fixed card             |
| `KnowledgeArticle.vue` | Article page body                     |
| `KnowledgeToc.vue`     | Contents list                         |
| `KnowledgeBlock.vue`   | One block: paragraph, list or note    |
| `KnowledgeExample.vue` | Example figure                        |
| `KnowledgeTable.vue`   | Table, stacked on phones              |
| `KnowledgeActions.vue` | Action band                           |
| `KnowledgeSources.vue` | Source list                           |
| `KnowledgeMore.vue`    | Other articles of the group           |
| `KnowledgeLink.vue`    | A link to an article from the product |

All live in `apps/web/app/components/knowledge/` and compose the shared
primitives; none adds element-level CSS beyond layout utilities
([web](../web.md#application-ui)).
