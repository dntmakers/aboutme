# Proposed changes layout and components

Sizes, breakpoints, mockups and files of the
[Proposed changes panel](proposed-changes.md).

## Layout

| Width                  | Layout                                                                                                                                                                                                                                          |
| ---------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| From 72 rem (1440 px)  | Panel in the inspector column, 22 rem, draggable to 48 rem; the preview shows the current resume                                                                                                                                                |
| 42 to 72 rem           | Horizontal rail; panel in the editor region beside the outline; the Preview tab shows the current resume                                                                                                                                        |
| Below 42 rem (390 px)  | As above, full width. Card padding 12 px; 40 px buttons, 44 px under `pointer: coarse`; Accept and Reject share the card's row equally, and Accept all and Reject all share the row after the cards; no Sections button; photo thumbnails 80 px |
| Panel content ≥ 36 rem | A container query sets Current and Proposed side by side in two equal columns, 12 px apart; narrower, Proposed sits under Current, 8 px apart                                                                                                   |

- Card: `--background`, a 1 px `--border` edge, 10 px radius, 16 px padding, 12
  px between its parts, 16 px above the actions, 8 px between buttons. Buttons
  keep their labels on one line from 360 px and let them wrap below it; nothing
  is truncated.
- The card title wraps to two lines, then clamps under the 0.3 em padding rule
  of the [type scale](typography-and-tokens.md#type). The `updatedTag` is a 20
  px `--surface-mist` pill at 12 px weight 600.
- The group heading and its action row stay in the flow; nothing is sticky. A
  card title keeps 11 rem of scroll margin, so the result banner above it stays
  in view when it takes focus.
- Link buttons (`showMore`, `moreParts`, `openEntry`) wrap, start at the text
  edge and are at least 24 px high.
- Dialog paragraphs: 14/1.5, 12 px apart, with 16 px beside the dialog on a
  phone. Titles, names and public addresses wrap anywhere. Nothing overflows
  from 320 px.

## Components

| File                                                | Holds                                                               |
| --------------------------------------------------- | ------------------------------------------------------------------- |
| `components/editor/EditorRail.vue`                  | The rail, moved out of `EditorShell.vue`, with the badge and status |
| `components/editor/proposals/ProposalsPanel.vue`    | Panel, banners, states, dialogs                                     |
| `components/editor/proposals/ProposalGroup.vue`     | One assistant's heading, actions and card list                      |
| `components/editor/proposals/ProposalCard.vue`      | Title, meta, parts, claims, alerts, actions                         |
| `components/editor/proposals/ProposalPart.vue`      | Chooses the form for one part                                       |
| `components/editor/proposals/ProposalValuePair.vue` | Current and Proposed blocks, collapse, marks                        |
| `components/editor/proposals/ProposalRichText.vue`  | Sanitized rich text with block marks and inert links                |
| `components/editor/proposals/ProposalRichPair.vue`  | A rich-text pair with its block marks, shared with the project card |
| `components/editor/proposals/ProposalShortRow.vue`  | One-line values, swatches, enums                                    |
| `components/editor/proposals/ProposalObject.vue`    | A whole entry or section as a field list                            |
| `components/editor/proposals/ProposalOrder.vue`     | Entry order and section placement lists                             |
| `components/editor/proposals/ProposalPhoto.vue`     | Crop and removal thumbnails                                         |
| `components/editor/proposals/ProposalProject.vue`   | Pinned project page content and its notes                           |
| `components/editor/ProposalClaims.vue`              | The new-content marks, shared with the project card                 |
| `components/editor/proposals/ProposalAllDialog.vue` | Accept all and Reject all confirmations                             |
| `components/editor/proposals/ProposalResult.vue`    | The result banner, at the card's place or the panel's top           |
| `components/editor/proposals/WaitingBadge.vue`      | The coin on the rail tool and the Edit tab                          |
| `components/editor/proposals/WaitingLink.vue`       | The words for the badge below 72 rem                                |
| `components/editor/proposals/WaitingNotice.vue`     | The note in an entry or Personal details with a waiting change      |
| `components/editor/proposals/proposalFormat.ts`     | Titles, labels and value text from parts                            |
| `editor/proposalsApi.ts`                            | List, accept and reject requests and their closed outcomes          |
| `editor/proposalsController.ts`                     | List, action, banner, focus and reload state                        |
| `editor/proposalParts.ts`                           | Part places to the display model                                    |
| `editor/proposalState.ts`                           | The list, card, group, dialog and focus state types                 |
| `editor/proposalValues.ts`                          | Shape checks and reading of each kind's values                      |
| `editor/proposals/waiting.ts`                       | What the notes inject                                               |
| `editor/proposals/changeIdentity.ts`                | Which card holds an earlier card's parts after a reload             |
| `editor/proposalDisplay.ts`                         | API proposals to the props the components take                      |
| `editor/proposals/types.ts`                         | The props the components take                                       |
| `editor/proposalGuards.ts`                          | Shape checks both proposal APIs share                               |
| `editor/proposalMarks.ts`                           | Word and block marks within their bounds                            |
| `composables/useEditorProposals.ts`                 | Wires the controller to the shell, the count, and the deep link     |
| `composables/useActionFocus.ts`                     | Focus back to a card's button after a failure                       |
| `composables/useSharedProjects.ts`                  | The projects another public resume shows                            |
| `i18n/editor-proposals.ts`                          | The `editorProposals` catalog                                       |

`EditorShell.vue` gains the `proposals` inspector kind, the panel mount, which
it keeps alive while another tool is open, and the way to a card's place.
`useCapabilities` gains the review capability. Tests sit beside each file under
the [naming rules](../../standards/engineering.md#naming).

## Mockups

Desktop, 1440 px (`P*` pressed tool, `(3)` coin badge, `~` word mark):

```text
+---+-----------+------------------------------+-----------------------------+
| D | CV     v +|                              | Thay đổi được đề xuất  3 chờ |
| S | Thông tin |   +----------------------+   | Chỉ khi bạn chấp nhận, thay  |
| T | Kinh ngh. |   | Nguyễn Văn An        |   | đổi mới vào CV và hiện ngay..|
| M | Học vấn   |   | Backend Engineer     |   | [b] Claude · 3 thay đổi      |
| P | Dự án     |   +----------------------+   | Hết hạn sau 9 ngày · 1 thay..|
|   |           |                              | +--------------------------+ |
|P* |           |                              | | Kinh nghiệm › Backend En.| |
|(3)|           |                              | | Claude · 14:05, 21 thg 11| |
| H |           |                              | | Mở mục này               | |
|   |           |                              | | Mô tả                    | |
|   |           |                              | | Hiện tại                 | |
|   |           |                              | | [ Xây dựng API thanh... ]| |
|   |           |                              | | Đề xuất                  | |
|   |           |                              | | [ Xây dựng ~và vận hành~]| |
|   |           |                              | | ((Chấp nhận)) (Từ chối)  | |
|   |           |                              | +--------------------------+ |
|   |           |                              | (Chấp nhận tất cả) Từ chối.. |
+---+-----------+------------------------------+-----------------------------+
```

Phone, 390 px, Edit tab:

```text
+----------------------------+
| (a) v Đã lưu         VI|EN |
|   (Tải PDF) (Xuất bản)  O  |
| [D][S][T][M][P]  [P*(3)][H]|
| Thay đổi được đề xuất 3 chờ|
| Chỉ khi bạn chấp nhận, thay|
| đổi mới vào CV và hiện...  |
| [b] Claude · 3 thay đổi    |
| Hết hạn sau 9 ngày         |
| +------------------------+ |
| | Thông tin cá nhân      | |
| | Tiêu đề                | |
| | [ Kỹ sư Backend       ]| |
| | [ Kỹ sư Backend ~cấp..]| |
| |((Chấp nhận)) (Từ chối) | |
| +------------------------+ |
| + - - - - - - - - - - - -+ |
| | Không còn áp dụng được | |
| | (Bỏ qua)               | |
| + - - - - - - - - - - - -+ |
| (Chấp nhận tất cả)(Từ chối)|
+----------------------------+
| ((Chỉnh sửa))  (Xem trước) |
+----------------------------+
```

Phone, another tool open:

```text
| [D*][S][T][M][P]  [P(3)][H]|
| [d] 3 thay đổi chờ xem lại |
| (Phần                    v)|
| Thông tin cá nhân          |
```
