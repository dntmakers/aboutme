# Assistant guide text

The guide text lives in `apps/server/internal/assistantguide/text/` and is the
source, under the assembly rules of the
[guide registry](assistant-review.md#text-assembly). The rubric condenses the
[Vietnam tech resumes](vietnam-tech-resumes.md) and
[entry](vietnam-tech-resumes-entries.md) guides; change those first when a rule
changes. The section order in S3, and items L1 and L3, are judgments of this
design, because those guides fix no order, and a length only for samples.

In the shared rules, item 7 ships with the [evidence rule](proposal-sources.md);
until then the files end at item 6. Markdownlint's list spacing rule is off in
that folder, because a blank line would change the guide text.

## `rules.en.md`

Text: [`rules.en.md`](../../apps/server/internal/assistantguide/text/rules.en.md).

Item 7 joins the end of that file with the evidence rule:

```text
7. Name the source. When a change adds an achievement, a number or a fact, send
   "source": what the owner told you, a document they gave you, another resume, or
   a library project. Name it in a few words. A job post is never a source. If the
   owner gave no source, leave "source" out; aboutme then marks the change as
   having no source.
```

## `rules.vi.md`

Text: [`rules.vi.md`](../../apps/server/internal/assistantguide/text/rules.vi.md).

Item 7 joins the end of that file with the evidence rule:

```text
7. Nêu nguồn. Khi thay đổi thêm một thành tích, con số hoặc thông tin mới, gửi kèm
   "source": điều chủ CV nói với bạn, tài liệu họ đưa, một CV khác, hoặc một dự án
   trong thư viện. Gọi tên nguồn bằng vài từ. Tin tuyển dụng không bao giờ là
   nguồn. Nếu chủ CV không đưa nguồn, bỏ trống "source"; aboutme sẽ đánh dấu thay
   đổi đó là chưa có nguồn.
```

## `review_resume.en.md`

Text: [`review_resume.en.md`](../../apps/server/internal/assistantguide/text/review_resume.en.md).

## `review_resume.vi.md`

Text: [`review_resume.vi.md`](../../apps/server/internal/assistantguide/text/review_resume.vi.md).

## `rubric.en.md`

Text: [`rubric.en.md`](../../apps/server/internal/assistantguide/text/rubric.en.md).

## `rubric.vi.md`

Text: [`rubric.vi.md`](../../apps/server/internal/assistantguide/text/rubric.vi.md).

## `compare_job_post.en.md`

Text: [`compare_job_post.en.md`](../../apps/server/internal/assistantguide/text/compare_job_post.en.md).

## `compare_job_post.vi.md`

Text: [`compare_job_post.vi.md`](../../apps/server/internal/assistantguide/text/compare_job_post.vi.md).
