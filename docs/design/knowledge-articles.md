# Knowledge articles

The first set of [Knowledge](knowledge.md) articles: the list, and the sections
of each. The Knowledge design owns the routes, the content format and the
writing rules; the article modules hold the text itself.

## Page list

The first set has nine articles in three groups.

| Group   | Vietnamese       | English           | Slug                  | Ships with          |
| ------- | ---------------- | ----------------- | --------------------- | ------------------- |
| `write` | Viết CV          | Write your resume | `resume-language`     | First release       |
| `write` |                  |                   | `resume-sections`     | First release       |
| `write` |                  |                   | `english-terms`       | First release       |
| `write` |                  |                   | `achievement-bullets` | First release       |
| `write` |                  |                   | `entry-details`       | First release       |
| `write` |                  |                   | `ats-basics`          | First release       |
| `start` | Mới vào nghề     | Starting out      | `first-resume`        | First release       |
| `start` |                  |                   | `projects-as-proof`   | First release       |
| `grow`  | Tiến bộ mỗi ngày | Keep growing      | `keep-a-record`       | [Tracks](tracks.md) |

The `grow` group also shows one fixed card for the MCP guide, so it is never
empty.

## Article outlines

Each outline lists the `h2` sections in order. "Guide" names the section of the
resume guide the text comes from.

### `resume-language`

"CV tiếng Việt hay tiếng Anh: chọn thế nào?" / "Vietnamese or English: choosing
your resume language". Guide:
[Choose the resume language first](vietnam-tech-resumes.md#choose-the-resume-language-first).

1. One resume, one language: why a mixed page reads badly.
2. Match the job post: the five situations as a table.
3. Keeping both versions: two resumes of the same career, the same level in
   both, and what the language twin copies and leaves for you to rewrite.
4. What changes with the language: date format, photo and birth year, Zalo.

Actions: Create your resume (`/app/resumes`); See templates (`/templates`).

### `resume-sections`

"CV IT cần những mục nào?" / "Which sections a tech resume needs". Guide:
[Section headings](vietnam-tech-resumes.md#section-headings).

1. The headings recruiters and parsers look for: the ten headings as a table,
   Vietnamese and English, with what each holds.
2. An order that works: summary, experience, projects, skills, education, then
   the rest; freshers move education and projects up.
3. Contact details are not a section: what goes in the header.
4. What to leave out: gender, marital status, hometown, ID number; when a photo
   and a birth year are expected.
5. Good and invented headings: three examples of each.

Actions: See templates (`/templates`).

### `english-terms`

"Giữ thuật ngữ tiếng Anh trong CV tiếng Việt" / "Keeping English terms in a
Vietnamese resume". Guide:
[English inside a Vietnamese resume](vietnam-tech-resumes.md#english-inside-a-vietnamese-resume)
and
[Job titles and headlines](vietnam-tech-resumes.md#job-titles-and-headlines).

1. Why translating every term hurts: one sentence written three ways.
2. Keep in English: titles, levels, languages, tools, practice names.
3. Write in Vietnamese: the sentence, verbs, domain, units and numbers.
4. Spell names as their projects do: `Node.js`, `PostgreSQL`, `JavaScript`.
5. Titles and headlines: the four headline pairs; `Fresher` and `Entry-level`.
6. No pronouns: start with the verb.

Actions: Create your resume (`/app/resumes`); See templates (`/templates`).

### `achievement-bullets`

"Viết gạch đầu dòng có kết quả, không chỉ có nhiệm vụ" / "Write bullets that
show results, not duties". Guide:
[Accomplishment bullets](vietnam-tech-resumes.md#accomplishment-bullets).

1. The shape of a bullet: verb, scope, technology, result; three to five per
   job.
2. Vietnamese patterns: the five patterns, each with its example.
3. English patterns: tense and four examples.
4. Five weak bullets and why each fails.
5. When numbers are confidential: ranges and relative changes; never invent one.
6. Outsourcing and freelance work: one entry per employer, one bullet per
   project.

Actions: Create your resume (`/app/resumes`); Write a project once
(`/app/projects`).

### `entry-details`

"Ngày tháng, học vấn, ngoại ngữ và chứng chỉ" / "Dates, education, languages and
certificates". Guide: [entry rules](vietnam-tech-resumes-entries.md).

1. Dates: use the date fields; `MM/YYYY` and `Mon YYYY`; three bad forms.
2. Places and employers: city then country; describing a confidential employer;
   a short honest reason for a short job or a gap.
3. Languages: the test and score in the name; TOEIC, IELTS and JLPT scales with
   their sources; describing use when there is no test.
4. Education: degree and school as separate fields; GPA with its scale; awards
   and a graduation project as bullets.
5. Certificates and links: official English titles; which links to show; Zalo by
   resume language.

Actions: Create your resume (`/app/resumes`); See templates (`/templates`).

### `ats-basics`

"ATS đọc được gì trong CV của bạn?" / "What an ATS reads in your resume". Guide:
[What an ATS reads](vietnam-tech-resumes.md#what-an-ats-reads).

1. What a parser gets: plain text in reading order; what it drops.
2. Six habits that keep text readable: the guide's list.
3. Skills as text: good and bad skill entries; what a level bar means.
4. Check your own resume: the template page's "What an ATS reads" tab.

Actions: See what an ATS reads on a template (`/templates`).

### `first-resume`

"CV đầu tiên khi chưa có kinh nghiệm" / "Your first resume with no work
experience". Guide: the fresher rules in
[Education](vietnam-tech-resumes-entries.md#education),
[Certifications and links](vietnam-tech-resumes-entries.md#certifications-and-links),
[Section headings](vietnam-tech-resumes.md#section-headings) and the
Fresher/Intern row of [Role notes](vietnam-tech-resumes.md#role-notes).

1. What stands in for experience: projects, a graduation project, an internship,
   awards.
2. An objective in two lines: role, stack, what you want to do.
3. Education first: GPA with its scale and when to list it; one or two awards.
4. Projects carry the page: scope, stack and result for each; link to
   `projects-as-proof`.
5. Skills you can defend: one stack, Git, SQL; six to ten exact names.
6. Certificates that fill a gap, and when to drop them.
7. One page, checked: a short list to read before sending.

Actions: Start from a fresher template (`/templates?role=fresher`).

### `projects-as-proof`

"Biến dự án thành bằng chứng" / "Turn projects into proof". Guide: the project
rules in [Education](vietnam-tech-resumes-entries.md#education) and
[Certifications and links](vietnam-tech-resumes-entries.md#certifications-and-links);
product: [projects](projects.md) and [GitHub evidence](github-evidence.md).

1. A project a reader can check: what it does, your role, the stack, the result,
   a link.
2. Write it once: the project library, and choosing which resumes show a
   project.
3. A page for each project: what the public project page shows and that it
   follows the resume's publish settings.
4. Evidence from GitHub: what "confirmed" means for a repository, a merged pull
   request and a release, and what is never counted.
5. Pick two or three: relevance over count; link a GitHub profile only when its
   pinned work is real.

Actions: Open your projects (`/app/projects`).

### `keep-a-record`

"Ghi lại việc bạn học và làm" / "Keep a record of what you learn and do".
Product: [tracks](tracks.md).

1. Why a record helps: details fade; a bullet needs a scope and a result you can
   still name.
2. What to write: the five kinds of entry, with one short example each.
3. A two-minute habit: date, title, two lines, the technologies.
4. From a record to a project: starting a project from an entry and adding an
   entry to a project.
5. Private by design: only you read it, and a connected assistant does not; what
   deletion and the data export do.

Actions: Open your tracks (`/app/tracks`).
