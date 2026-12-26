# Skills page

Status: designed 2026-12-25 and decided as written below. The page and the MCP
guide lines are implemented; their unit and browser tests have no recorded run.
The [skill evidence design](../skill-evidence.md) owns the rules, the API and
the guides. This document owns the workspace page, its states, its copy, and the
lines the [MCP guide](../mcp-guide.md) gains.

The page answers one question for the owner: which skills on my resumes have
work behind them that a reader could check? It reads
`GET /api/v1/skill-evidence` once and changes nothing.

## Navigation

- The route is `/app/skills`, a signed-in workspace route: opened signed out it
  goes to sign in and returns. It joins the localized routes, and its title is
  “Kỹ năng · aboutme” or “Skills · aboutme”.
- The [menu](shell-and-editor.md#menu-button) lists Skills (“Kỹ năng”) after
  Tracks, with the lucide `ListChecks` icon.
- The chosen resume and evidence filter live in the address as `resumeId` and
  `evidence` (`github`, `project` or `none`); All is no parameter. A choice
  replaces the address without a request, so Back from a resume or a project
  returns to the same list. A value the page cannot use, or any other parameter,
  is dropped once the data is there. Sign in returns to the full address.
- The Projects list shows a text link under its lead: `projects.skillsLink`.
- The header bar gains no link. The signed-in bar is full at 768 px
  ([shell](shell-and-editor.md#authenticated-chrome-and-editor)), and this page
  is visited far less often than Resumes or Projects.

## Layout

| Measure                 | Below 48 rem (390 px)            | From 48 rem (1440 px)                       |
| ----------------------- | -------------------------------- | ------------------------------------------- |
| Column                  | Full width in the shell gutters  | 60 rem, centered in the shell column        |
| Top and bottom padding  | 32 px and 64 px                  | 48 px and 96 px                             |
| Header to private note  | 16 px                            | 16 px                                       |
| Note to controls        | 24 px                            | 32 px                                       |
| Controls to list        | 16 px                            | 16 px                                       |
| Row padding             | 16 px                            | 20 px by 24 px                              |
| Row                     | Stacked, projects under the name | Two columns: 18 rem and the rest, 32 px gap |
| List to the notes below | 24 px                            | 24 px                                       |

The page sits on `--background` with the workspace shell and no footer, in both
themes from the tokens alone. It adds no token, no state color and no seal red.

### Header

`PageHeader` holds the h1 `title` at 32/1.3, weight 800, with `tabindex="-1"`,
and the `lead` at 16/1.6 in `--muted-foreground`, at most 40 rem wide. Its
action slot holds Reload, a 36 px outline pill with the lucide `RotateCw` icon
and the label `reload`; below 40 rem it is a 36 px icon pill named by the same
label.

Under the header, the private note: a `--surface-mist` panel with a 10 px
radius, 12 px by 16 px padding, a 16 px lucide `Lock` icon in
`--muted-foreground`, an 8 px gap, and `privateNote` at 14/1.5.

### Controls

- **Resume.** A `SelectField` labeled `resumeLabel`, 40 px high and 44 px under
  `pointer: coarse`, 16 rem wide from 40 rem and full width below. Its options
  are `allResumes`, then each resume title in list order. It is absent when the
  account has fewer than two resumes. Choosing one filters the loaded data and
  sends no request.
- **Evidence.** A radio group named `filterLabel`, 12 px under the select, with
  the chip look of the [Library rows](library-filters.md#desktop-rows): 36 px
  high (44 px under `pointer: coarse`), 16 px side padding, 8 px gaps, wrapping,
  never scrolling sideways; the selected chip is an ink pill. The chips are
  `filterAll`, `filterGithub`, `filterProject` and `filterNone`, each with the
  number of skills it holds for the chosen resume. `filterGithub` is absent when
  `evidenceAvailable` is false.

The numbers are list sizes. The page shows no percentage, meter, chart, total
line or badge, and never colors a row by its state.

### List

The skills are a `ul` named `listLabel` in one `--card` card with a `--border`
edge and `--radius-card`, rows separated by `--hairline` rules, in the order the
API returns. A row holds:

- a 20 px mark in `--muted-foreground`, `aria-hidden`, aligned with the first
  line of the name: lucide `FolderGit2` for `github`, `Folder` for `project`,
  `CircleDashed` for `none`;
- the skill name as an `h2` at 15/1.5, weight 600, with `translate="no"`,
  wrapping with `overflow-wrap: anywhere`, never truncated;
- the state label under it at 14/1.5 in `--muted-foreground`: `stateGithub`,
  `stateProject` or `stateNone`. The label is always shown, so the state never
  depends on the mark;
- resume tags, 8 px under the label, only when All resumes is chosen and the
  account has two or more: the visually hidden text `listedOn`, then one
  `--surface-mist` pill per resume, 12 px weight 600, 4 px by 10 px padding, 6
  px apart, at most 16 rem wide and truncated with the full title in `title`;
- the projects, in the second column or under the label.

Projects are a `ul` named `projectsLabel`, 12 px between items. An item is the
project name as a link to `/app/projects/{id}` at 15/1.5, weight 600, in
`--link`, underlined on hover and focus, and one meta line at 14/1.5 in
`--muted-foreground` whose parts are joined by “ · ”:

| Part                             | Shown when                                                                 |
| -------------------------------- | -------------------------------------------------------------------------- |
| `githubItems` or `noGithubItems` | `evidenceAvailable` is true                                                |
| `writtenAs` with the technology  | The technology differs from the skill name after trimming and lower-casing |
| `notShown`                       | None of the resumes that list the skill shows the project                  |

The first three projects show. A ghost pill, 36 px high, with `moreProjects` and
`aria-expanded` shows the rest in place and then reads `fewerProjects`.

A `none` row shows `noneHint` at 14/1.5 in `--muted-foreground` in place of the
projects. Under it, wrapping with a 20 px gap, sit one `openResume` link to
`/app/resumes/{id}` for each resume that lists the skill, only the chosen one
when a resume is chosen, and the link `openProjects` to `/app/projects`: the fix
is either how the name is written or a project that lacks it. With an empty
library the row shows its state label alone, because the banner above the list
already says what to do. The page never adds a technology to a project itself.

Under the list, at 14/1.5 in `--muted-foreground` and at most 44 rem wide:
`matchNote`; then `githubNote` when `evidenceAvailable` is true; then
`assistantNote` with its link to `/guide/mcp#guide-can-cannot-heading`, the
guide section that describes what the assistant reads; 12 px between them.

## States

| State                   | What the page shows                                                                                                                                                        |
| ----------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Loading                 | The header and note, then five 64 px skeleton rows in the card; no controls; Reload held                                                                                   |
| Ready                   | The controls, the list and the notes under it, as Layout describes                                                                                                         |
| No resumes              | A bordered 10 px panel: `emptyResumesTitle` as an h2, `emptyResumesBody`, and `createResume`, a main pill to `/app/resumes`, since `/app/new` needs a template or a sample |
| Resumes without a skill | The same panel with `emptySkillsTitle`, `emptySkillsBody` and `openResumes`, an outline pill to `/app/resumes`                                                             |
| Empty library           | An info `StatusBanner` above the controls with `emptyLibrary` and the link `openProjects`; the list shows as usual                                                         |
| Filter with no skill    | The card holds one row with `emptyFilter`; the controls stay                                                                                                               |
| `truncated`             | `truncated` as the first note under the list                                                                                                                               |
| Load failed             | An error `StatusBanner` with `loadFailed` and Try again; no controls or list                                                                                               |
| Rate limited            | The same banner with `rateLimited`; Try again is disabled until any `Retry-After` passes                                                                                   |
| Session lost            | The workspace sign-in redirect, returning to `/app/skills`                                                                                                                 |
| Reload in flight        | The list stays, Reload shows a spinner and is held, the card is `aria-busy`; a failure keeps the list and adds the error banner                                            |

The page reads once when it opens and again on Reload or Try again. It does not
poll, listen for events, or read when the tab regains focus. After a reload the
chosen resume and filter stay when they still exist; otherwise they return to
All resumes and All.

## Accessibility

- One `h1`; each skill is an `h2`, so a screen reader can move from skill to
  skill. The DOM order is the visual order at every width.
- The evidence filter is one tab stop. Left and Right move and select, Home and
  End jump. A chip's accessible name is `filterName`, which speaks the number as
  a count of skills.
- A polite live region reads `showing` after a filter or resume change and
  `reloaded` after a reload. Errors are `role="alert"`. After Try again succeeds
  focus moves to the `h1`; after it fails, back to Try again. Reload and Try
  again use `aria-disabled` while they are held, so neither drops focus.
- Every state has its text label. Marks are `aria-hidden` and keep their shape
  under `forced-colors: active`; chips keep a visible border there.
- Links name their destination: a project link is the project's name, and
  `openProjects` names Projects. The disclosure pill names how many projects it
  shows.
- Targets are at least 44 px under `pointer: coarse`. Focus is a 2 px `--ring`
  at a 2 px offset. Text meets WCAG AA on `--card` and `--surface-mist` in both
  themes, measured on the built page.
- Nothing overflows sideways from 320 px. Names and technologies wrap; resume
  tags truncate under the 0.3 em padding rule of the
  [type scale](typography-and-tokens.md#type).
- No motion beyond the 150 ms color transition and the skeleton pulse; reduced
  motion makes both instant and static.
- A locale toggle rerenders the copy in place, keeps the chosen resume, the
  filter, open disclosures and any error, and sends nothing. Skill names,
  technologies, project names and resume titles are user text and are never
  translated.

## Copy

Keys live in a `skills` catalog; `shell.skills` names the menu item and
`projects.skillsLink` the link on Projects. `{skill}`, `{text}` and `{n}` render
as text, never HTML. English picks the singular when `{n}` is 1; Vietnamese has
one form.

| Key                                     | Vietnamese                                                                                                                                                                                                                                                                                                                                                    | English                                                                                                                                                                                                                                                                                                                                                                     |
| --------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `shell.skills`, `title`                 | Kỹ năng                                                                                                                                                                                                                                                                                                                                                       | Skills                                                                                                                                                                                                                                                                                                                                                                      |
| `projects.skillsLink`                   | Xem kỹ năng nào đã có bằng chứng                                                                                                                                                                                                                                                                                                                              | See which skills have evidence                                                                                                                                                                                                                                                                                                                                              |
| `lead`                                  | Xem kỹ năng nào trong CV của bạn đã có dự án hoặc bằng chứng GitHub đi kèm.                                                                                                                                                                                                                                                                                   | See which skills on your resumes have a project or GitHub evidence behind them.                                                                                                                                                                                                                                                                                             |
| `privateNote`                           | Chỉ mình bạn thấy trang này. Trang không chấm điểm, và không có gì ở đây xuất hiện trên CV công khai.                                                                                                                                                                                                                                                         | Only you see this page. It gives no score, and nothing here appears on a public resume.                                                                                                                                                                                                                                                                                     |
| `reload`, `reloaded`                    | Tải lại · Đã tải lại.                                                                                                                                                                                                                                                                                                                                         | Reload · Reloaded.                                                                                                                                                                                                                                                                                                                                                          |
| `resumeLabel`, `allResumes`             | CV · Tất cả CV                                                                                                                                                                                                                                                                                                                                                | Resume · All resumes                                                                                                                                                                                                                                                                                                                                                        |
| `filterLabel`                           | Lọc theo bằng chứng                                                                                                                                                                                                                                                                                                                                           | Filter by evidence                                                                                                                                                                                                                                                                                                                                                          |
| `filterAll(n)`                          | Tất cả · {n}                                                                                                                                                                                                                                                                                                                                                  | All · {n}                                                                                                                                                                                                                                                                                                                                                                   |
| `filterGithub(n)`                       | Có bằng chứng GitHub · {n}                                                                                                                                                                                                                                                                                                                                    | GitHub evidence · {n}                                                                                                                                                                                                                                                                                                                                                       |
| `filterProject(n)`                      | Có dự án · {n}                                                                                                                                                                                                                                                                                                                                                | In a project · {n}                                                                                                                                                                                                                                                                                                                                                          |
| `filterNone(n)`                         | Chưa có bằng chứng · {n}                                                                                                                                                                                                                                                                                                                                      | No evidence yet · {n}                                                                                                                                                                                                                                                                                                                                                       |
| `filterName(label, n)`                  | {label}, {n} kỹ năng                                                                                                                                                                                                                                                                                                                                          | {label}, {n} skills                                                                                                                                                                                                                                                                                                                                                         |
| `listLabel`                             | Kỹ năng trong CV của bạn                                                                                                                                                                                                                                                                                                                                      | Skills on your resumes                                                                                                                                                                                                                                                                                                                                                      |
| `stateGithub`                           | Có trong dự án kèm bằng chứng GitHub                                                                                                                                                                                                                                                                                                                          | In a project with GitHub evidence                                                                                                                                                                                                                                                                                                                                           |
| `stateProject`                          | Có trong dự án                                                                                                                                                                                                                                                                                                                                                | In a project                                                                                                                                                                                                                                                                                                                                                                |
| `stateNone`                             | Chưa có bằng chứng                                                                                                                                                                                                                                                                                                                                            | No evidence yet                                                                                                                                                                                                                                                                                                                                                             |
| `listedOn`                              | Có trong CV:                                                                                                                                                                                                                                                                                                                                                  | Listed on:                                                                                                                                                                                                                                                                                                                                                                  |
| `projectsLabel(skill)`                  | Dự án dùng {skill}                                                                                                                                                                                                                                                                                                                                            | Projects that use {skill}                                                                                                                                                                                                                                                                                                                                                   |
| `githubItems(n)`                        | {n} mục GitHub đã xác nhận                                                                                                                                                                                                                                                                                                                                    | {n} confirmed GitHub items                                                                                                                                                                                                                                                                                                                                                  |
| `noGithubItems`                         | chưa gắn mục GitHub nào                                                                                                                                                                                                                                                                                                                                       | no GitHub items attached                                                                                                                                                                                                                                                                                                                                                    |
| `writtenAs(text)`                       | ghi là “{text}”                                                                                                                                                                                                                                                                                                                                               | written as “{text}”                                                                                                                                                                                                                                                                                                                                                         |
| `notShown`                              | chưa hiện trên CV nào có kỹ năng này                                                                                                                                                                                                                                                                                                                          | not shown on a resume that lists this skill                                                                                                                                                                                                                                                                                                                                 |
| `moreProjects(n)`, `fewerProjects`      | Xem thêm {n} dự án · Thu gọn                                                                                                                                                                                                                                                                                                                                  | Show {n} more projects · Show fewer                                                                                                                                                                                                                                                                                                                                         |
| `noneHint`                              | Chưa có dự án nào trong thư viện ghi công nghệ này. Nếu bạn đã dùng trong một dự án, hãy thêm vào phần Công nghệ của dự án đó. Nếu tên viết chưa đúng, hãy sửa trong CV.                                                                                                                                                                                      | No project in your library names this technology. If you used it in a project, add it to that project's technologies. If the name is written wrong, fix it on your resume.                                                                                                                                                                                                  |
| `openResume(title)`                     | Mở CV “{title}”                                                                                                                                                                                                                                                                                                                                               | Open resume “{title}”                                                                                                                                                                                                                                                                                                                                                       |
| `openProjects`                          | Mở Dự án                                                                                                                                                                                                                                                                                                                                                      | Open Projects                                                                                                                                                                                                                                                                                                                                                               |
| `matchNote`                             | Trang này so tên kỹ năng với phần Công nghệ của từng dự án, không phân biệt chữ hoa, chữ thường và số phiên bản. Một mục ghi nhiều kỹ năng cách nhau bằng dấu phẩy được tách thành từng kỹ năng; nhãn nhóm ở đầu như “Backend:” được bỏ qua. Tên có dấu gạch chéo như CI/CD hay HTML/CSS được giữ nguyên là một kỹ năng. Muốn tính riêng, hãy viết HTML, CSS. | This page compares each skill name with the technologies of each project, ignoring letter case and version numbers. An entry that lists several skills separated by commas is split into single skills, and a group label in front, such as “Backend:”, is left out. A name with a slash, such as CI/CD or HTML/CSS, stays one skill. To count them apart, write HTML, CSS. |
| `githubNote`                            | Bằng chứng GitHub là kho mã, pull request hoặc bản phát hành bạn đã gắn vào dự án. GitHub xác nhận bạn là tác giả hoặc chủ sở hữu của mục đó, không xác nhận kỹ năng.                                                                                                                                                                                         | GitHub evidence is a repository, pull request or release you attached to a project. GitHub confirms that you authored or own that item, not the skill.                                                                                                                                                                                                                      |
| `assistantNote`, its link               | Trợ lý AI của bạn có thể đọc trang này để gợi ý bước tiếp theo hoặc giúp bạn luyện phỏng vấn. · Xem cách kết nối                                                                                                                                                                                                                                              | Your AI assistant can read this page to suggest next steps or help you practice for an interview. · See how to connect                                                                                                                                                                                                                                                      |
| `emptyResumesTitle`, `emptyResumesBody` | Bạn chưa có CV nào · Hãy tạo một CV và thêm phần Kỹ năng để xem bằng chứng ở đây.                                                                                                                                                                                                                                                                             | You have no resumes yet · Create a resume and add a Skills section to see evidence here.                                                                                                                                                                                                                                                                                    |
| `createResume`, `openResumes`           | Tạo CV · Mở danh sách CV                                                                                                                                                                                                                                                                                                                                      | Create a resume · Open your resumes                                                                                                                                                                                                                                                                                                                                         |
| `emptySkillsTitle`, `emptySkillsBody`   | Chưa có kỹ năng nào trong CV · Hãy thêm phần Kỹ năng vào CV. Ghi mỗi kỹ năng một mục, hoặc nhiều kỹ năng cách nhau bằng dấu phẩy.                                                                                                                                                                                                                             | No skills on your resumes yet · Add a Skills section to a resume. Write one skill per entry, or several separated by commas.                                                                                                                                                                                                                                                |
| `emptyLibrary`                          | Thư viện dự án đang trống nên chưa có kỹ năng nào có bằng chứng. Hãy viết một dự án và ghi các công nghệ bạn đã dùng.                                                                                                                                                                                                                                         | Your project library is empty, so no skill has evidence yet. Write a project and name the technologies you used.                                                                                                                                                                                                                                                            |
| `emptyFilter`                           | Không có kỹ năng nào trong nhóm này.                                                                                                                                                                                                                                                                                                                          | No skills in this group.                                                                                                                                                                                                                                                                                                                                                    |
| `truncated`                             | Trang chỉ hiện 100 kỹ năng đầu tiên.                                                                                                                                                                                                                                                                                                                          | The page shows the first 100 skills only.                                                                                                                                                                                                                                                                                                                                   |
| `loading`, `loadFailed`                 | Đang tải kỹ năng · Không tải được trang Kỹ năng.                                                                                                                                                                                                                                                                                                              | Loading skills · Couldn't load your skills.                                                                                                                                                                                                                                                                                                                                 |
| `rateLimited`, `tryAgain`               | Bạn thao tác hơi nhanh. Hãy thử lại sau ít phút. · Thử lại                                                                                                                                                                                                                                                                                                    | Too many requests. Try again in a few minutes. · Try again                                                                                                                                                                                                                                                                                                                  |
| `showing(n)`                            | Đang hiện {n} kỹ năng                                                                                                                                                                                                                                                                                                                                         | Showing {n} skills                                                                                                                                                                                                                                                                                                                                                          |

## MCP guide lines

The [MCP guide copy](../mcp-guide-copy.md) gains these lines, each with the
release that ships its guide, after the lines of
[assistant review](../assistant-review.md#mcp-guide-copy).

- What your assistant can do, a new last item under Can, with the career guide
  - vi: Đọc trang Kỹ năng của bạn để gợi ý khoảng trống và bước tiếp theo cho vị
    trí bạn nhắm tới. Đó là lời khuyên, không phải điểm số.
  - en: Read your Skills page to suggest gaps and next steps for the role you
    want. It is advice, not a score.
- The same list, a further item, with the interview guide
  - vi: Đặt câu hỏi luyện phỏng vấn từ CV, dự án và tin tuyển dụng bạn dán vào
    cuộc trò chuyện. aboutme.vn không lưu câu hỏi, câu trả lời hay tin tuyển
    dụng.
  - en: Ask interview practice questions drawn from your resume, your projects
    and a job post you paste in the chat. aboutme.vn keeps none of the
    questions, answers or the post.
- Cannot, a new last item, with the career guide
  - vi: Xác nhận một kỹ năng, gắn bằng chứng GitHub hoặc chấm điểm bạn. Bằng
    chứng do bạn tự gắn trong mục Dự án.
  - en: Confirm a skill, attach GitHub evidence, or score you. You attach
    evidence yourself under Projects.
- Try a request, new examples
  1. - vi: Dựa trên CV “Backend 2026”, tôi cần làm gì để ứng tuyển vị trí Senior
       Backend Engineer? Hãy dùng hướng dẫn lộ trình nghề nghiệp của aboutme.
     - en: From my resume “Backend 2026”, what should I do next to apply for a
       Senior Backend Engineer role? Use the aboutme career path guide.
  2. - vi: Giúp tôi luyện phỏng vấn với CV “Backend 2026” và tin tuyển dụng này
       theo hướng dẫn của aboutme: (dán tin vào đây)
     - en: Help me practice for an interview with my resume “Backend 2026” and
       this job post, using the aboutme guide: (paste the post here)

The guide's claims table gains two rows: 30 tools (31 with change review on) and
four guides, sourced to the [MCP owner workflow](../mcp-owner-workflow.md) and
to [skill evidence](../skill-evidence.md#guides); and “keeps nothing from a
session”, sourced to
[session data](../skill-evidence.md#job-post-text-and-session-data).

## Files

| Path                                                                            | Content                                                                    |
| ------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `apps/web/app/pages/app/skills.vue`                                             | The route: loads, holds the chosen resume and filter, renders the states   |
| `apps/web/app/components/skills/SkillEvidenceFilters.vue`                       | The resume select and the evidence radio group                             |
| `apps/web/app/components/skills/SkillEvidenceList.vue`                          | The card and its rows                                                      |
| `apps/web/app/components/skills/SkillEvidenceRow.vue`                           | One skill: mark, name, label, resume tags                                  |
| `apps/web/app/components/skills/SkillEvidenceProjects.vue`                      | A skill's projects, the disclosure, and the `none` hint                    |
| `apps/web/app/components/skills/skillEvidence.ts`                               | Response types and guards over the generated client types                  |
| `apps/web/app/components/skills/skillEvidenceState.ts`                          | Pure state: filtering, the chip numbers, meta line parts                   |
| `apps/web/app/composables/skillEvidenceApi.ts`                                  | The read and its failure mapping                                           |
| `apps/web/app/composables/useSkillEvidence.ts`                                  | Load, reload and view state                                                |
| `apps/web/app/i18n/skills.ts`                                                   | The catalog above                                                          |
| `apps/web/app/i18n/shell.ts`, `meta.ts`, `projects.ts`, `locale.ts`, `guide.ts` | The menu label, page title, Projects link, localized route and guide lines |
| `apps/web/app/components/app/AccountMenu.vue`                                   | The menu item                                                              |
| `apps/web/app/components/projects/ProjectList.vue` or its page                  | The link under the lead                                                    |
| `apps/web/test/skills/`, `apps/web/e2e/skill-evidence.spec.ts`                  | The tests the [design](../skill-evidence.md#tests) names                   |

The frontend adds no dependency and no stored browser state. The primary
regenerates the web source manifest for the new files.
