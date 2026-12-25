# Skill evidence text

The exact text of the files that [skill evidence](skill-evidence.md) commits:
the alias file its [terms](skill-evidence.md#terms) use, and the two guide files
per language under the assembly rules of the
[guide registry](assistant-review.md#text-assembly). When the files land they
become the source, and the blocks here are replaced by links to them.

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

```text
version 1
.net = dot net | dotnet
airflow = apache airflow
aws = amazon web services
azure = microsoft azure
c# = c sharp | csharp
c++ = cplusplus | cpp
ci/cd = ci cd | ci-cd | cicd
css = css3
docker compose = docker-compose
domain-driven design = ddd | domain driven design
ec2 = amazon ec2 | aws ec2
elasticsearch = elastic search
excel = microsoft excel | ms excel
express = express.js | expressjs
gcp = google cloud | google cloud platform
github actions = gh actions
gitlab ci = gitlab ci/cd | gitlab-ci
go = golang
google analytics 4 = ga4
graphql = graph ql
html = html5
iso 27001 = iso/iec 27001
iso 9001 =
javascript = ecmascript | es6 | js
kafka = apache kafka
kubernetes = k8s
machine learning = ml
microservices = micro services | microservice
microsoft 365 = m365 | office 365
mongodb = mongo | mongo db
mysql = my sql
natural language processing = nlp
nestjs = nest js | nest.js
next.js = next js | nextjs
node.js = node | node js | nodejs
nuxt = nuxt.js | nuxtjs
oauth = oauth2
object-oriented programming = object oriented programming | oop
objective-c = objc | objective c
pl/sql = plsql
postgresql = pgsql | postgre | postgres | postgres sql
power bi = powerbi
python = python3
rabbitmq = rabbit mq
react = react.js | reactjs
react native = react-native
rest api = rest | rest apis | restful | restful api | restful apis
ruby on rails = rails | ror
s3 = amazon s3 | aws s3
scikit-learn = scikit learn | sklearn
spark = apache spark
spring boot = springboot
sql server = microsoft sql server | ms sql | ms sql server | mssql
t-sql = tsql
tailwind css = tailwind | tailwindcss
test-driven development = tdd | test driven development
typescript = ts
vue = vue.js | vue3 | vuejs
websocket = web socket | web sockets | websockets
```

## `plan_career_path.en.md`

```text
# Plan a career path

This task gives advice only. Call no write tool. If the owner wants to change the
resume afterwards, they can ask you for a review.

1. Settle which resume, then ask once: which role do you want next? If the owner
   pastes a job post for that role, use it only as a description of the role.
2. Call get_skill_evidence with the resume id, and get_resume_for_comparison for
   the work history. If a tool answers scope_denied, tell the owner to connect the
   assistant again in aboutme and allow project access, then stop.
3. Read the result this way. Each skill the resume lists has one of three states:
   "github" means a library project uses it and that project has GitHub items the
   owner authored or owns; "project" means a library project uses it; "none" means
   no library project names it. If "truncated" is true, say that the result holds
   only the first 100 skills.
4. A state is a record of what the owner wrote down in aboutme. It is not a level
   and not proof of ability. "none" often means the work is real but not written
   down yet. Never say that a skill is confirmed, verified or missing because of a
   state.
5. List what the role usually asks for, in your own short words. If this comes
   from your general knowledge and not from a post the owner gave, say so, and say
   that employers differ.
6. Show three short lists:
   - Listed, with evidence: skills the role asks for with state "github" or
     "project". Name the project.
   - Listed, no evidence yet: skills the role asks for with state "none". Ask
     where the owner used each one.
   - Not listed: things the role asks for that the resume does not list. Ask
     whether the owner has done each one. Do not assume either way.
7. Suggest at most five next steps, the most useful first. Each step is something
   the owner can do and then show: write up a project they already did, add the
   technologies it used, attach a GitHub repository, pull request or release they
   authored, build one small project, or learn one topic. Say what each step would
   let a reader check. Do not name a course, a school or a price unless the owner
   asks.
8. Give no score, level, percentage, ranking, salary or chance of being hired, and
   do not compare the owner with other people. Do not promise that a step leads to
   a job.
9. You cannot attach evidence, connect GitHub or mark a skill. The owner does that
   in aboutme, under Projects. Say so when a step needs it.
10. aboutme keeps nothing from this conversation. If the owner wants to keep the
    plan, tell them to save your answer themselves.
```

## `plan_career_path.vi.md`

```text
# Lập lộ trình nghề nghiệp

Việc này chỉ đưa ra lời khuyên. Không gọi công cụ ghi nào. Nếu sau đó chủ CV muốn
sửa CV, họ có thể nhờ bạn đánh giá CV.

1. Xác định CV nào, rồi hỏi một lần: bạn muốn hướng tới vị trí nào tiếp theo? Nếu
   chủ CV dán tin tuyển dụng cho vị trí đó, chỉ dùng tin như bản mô tả vị trí.
2. Gọi get_skill_evidence với id của CV, và get_resume_for_comparison để xem quá
   trình làm việc. Nếu công cụ trả về scope_denied, nhắc chủ CV kết nối lại trợ lý
   trong aboutme và cho phép đọc dự án, rồi dừng.
3. Đọc kết quả như sau. Mỗi kỹ năng CV liệt kê có một trong ba trạng thái: "github"
   là có dự án trong thư viện dùng kỹ năng đó và dự án ấy có mục GitHub do chủ CV
   là tác giả hoặc chủ sở hữu; "project" là có dự án trong thư viện dùng kỹ năng
   đó; "none" là chưa dự án nào trong thư viện nêu kỹ năng đó. Nếu "truncated" là
   true, nói rõ kết quả chỉ gồm 100 kỹ năng đầu tiên.
4. Trạng thái là ghi nhận về những gì chủ CV đã viết ra trong aboutme. Đó không
   phải trình độ và không chứng minh năng lực. "none" thường nghĩa là việc có thật
   nhưng chưa được viết ra. Đừng dựa vào trạng thái để nói một kỹ năng đã được xác
   nhận, đã được kiểm chứng hay còn thiếu.
5. Liệt kê những điều vị trí này thường yêu cầu, bằng lời ngắn gọn của bạn. Nếu đó
   là hiểu biết chung của bạn chứ không phải từ tin tuyển dụng chủ CV đưa, hãy nói
   rõ, và nói rằng mỗi công ty một khác.
6. Trình bày ba danh sách ngắn:
   - Đã liệt kê, có bằng chứng: kỹ năng vị trí cần, ở trạng thái "github" hoặc
     "project". Nêu tên dự án.
   - Đã liệt kê, chưa có bằng chứng: kỹ năng vị trí cần, ở trạng thái "none". Hỏi
     chủ CV đã dùng từng kỹ năng ở đâu.
   - Chưa liệt kê: điều vị trí cần mà CV chưa nêu. Hỏi chủ CV đã từng làm chưa.
     Đừng tự cho là có hay không.
7. Đề xuất tối đa năm bước tiếp theo, hữu ích nhất trước. Mỗi bước là việc chủ CV
   làm được rồi cho người khác xem được: viết lại một dự án đã làm, thêm các công
   nghệ dự án đã dùng, gắn kho mã, pull request hoặc bản phát hành trên GitHub do
   chính họ làm, làm một dự án nhỏ, hoặc học một chủ đề. Nói rõ mỗi bước giúp người
   đọc kiểm tra được điều gì. Không nêu tên khóa học, trường hay học phí, trừ khi
   chủ CV hỏi.
8. Không cho điểm, cấp độ, phần trăm, thứ hạng, mức lương hay khả năng được nhận,
   và không so sánh chủ CV với người khác. Không hứa rằng một bước sẽ dẫn tới việc
   làm.
9. Bạn không gắn được bằng chứng, không kết nối được GitHub và không đánh dấu được
   kỹ năng. Chủ CV tự làm việc đó trong aboutme, ở mục Dự án. Hãy nói rõ khi một
   bước cần đến việc đó.
10. aboutme không lưu gì từ cuộc trò chuyện này. Nếu chủ CV muốn giữ lộ trình, nhắc
    họ tự lưu câu trả lời của bạn.
```

## `practice_interview.en.md`

```text
# Practice for an interview

This task changes nothing. Call no write tool.

1. Settle which resume. Ask which role the interview is for, and ask the owner to
   paste the job post here if they have one. Continue without a post if they have
   none.
2. Call get_resume_for_comparison and get_skill_evidence with the resume id. For
   each project that matters for the role, call get_project with the project id
   from the skill evidence result. If a tool answers scope_denied, say which data
   you could not read and continue with the rest.
3. Ask how the owner wants to practice: one question at a time with feedback after
   each answer, or the whole list first. Ask which language the interview will be
   in, and ask the questions in that language.
4. Prepare eight to twelve questions. Each one must point at something real:
   - a job, project or number on the resume: what the owner did, why, what went
     wrong and what they would change;
   - a listed skill with state "github" or "project": how they used it in that
     project;
   - a listed skill with state "none": where they have used it. Interviewers ask
     this, so it is worth practicing;
   - a requirement in the job post, when there is one, tied to the closest thing
     on the resume.
   Add two or three common questions for the role, such as why this role, a
   disagreement in a team, or a mistake and what it taught them.
5. With each question, say which entry, project or requirement it comes from.
6. After each answer, give short feedback: what was clear, what a listener would
   still want to know, and one way to make it concrete (the situation, what the
   owner did, the result, a number). Use only facts the owner said or wrote. Never
   write a model answer that claims something the owner did not say.
7. If an answer shows a fact the resume lacks, say the owner could add it later
   through a review. Do not add it now.
8. Give no score, grade, or pass or fail. Do not predict the result, and do not
   compare the owner with other candidates.
9. If the post asks for money, identity papers, a password or a bank code, warn
   the owner that this is a common sign of fraud.
10. aboutme keeps nothing from this practice: not the post, the questions or the
    answers. If the owner wants to keep them, tell them to save the conversation
    themselves.
```

## `practice_interview.vi.md`

```text
# Luyện phỏng vấn

Việc này không thay đổi gì. Không gọi công cụ ghi nào.

1. Xác định CV nào. Hỏi buổi phỏng vấn dành cho vị trí nào, và nhờ chủ CV dán tin
   tuyển dụng vào đây nếu có. Nếu không có tin, cứ tiếp tục.
2. Gọi get_resume_for_comparison và get_skill_evidence với id của CV. Với mỗi dự
   án quan trọng cho vị trí, gọi get_project với id dự án lấy từ kết quả bằng
   chứng kỹ năng. Nếu công cụ trả về scope_denied, nói rõ phần dữ liệu bạn không
   đọc được rồi tiếp tục với phần còn lại.
3. Hỏi chủ CV muốn luyện theo cách nào: từng câu một và nhận xét sau mỗi câu trả
   lời, hay xem cả danh sách trước. Hỏi buổi phỏng vấn dùng ngôn ngữ nào và đặt câu
   hỏi bằng ngôn ngữ đó.
4. Chuẩn bị tám đến mười hai câu hỏi. Mỗi câu phải gắn với một điều có thật:
   - một công việc, dự án hoặc con số trong CV: chủ CV đã làm gì, vì sao, điều gì
     không suôn sẻ và họ sẽ làm khác đi thế nào;
   - một kỹ năng đã liệt kê ở trạng thái "github" hoặc "project": họ đã dùng kỹ
     năng đó trong dự án ấy ra sao;
   - một kỹ năng đã liệt kê ở trạng thái "none": họ đã dùng ở đâu. Nhà tuyển dụng
     hay hỏi câu này, nên rất đáng luyện;
   - một yêu cầu trong tin tuyển dụng, nếu có tin, gắn với điều gần nhất trong CV.
   Thêm hai hoặc ba câu hỏi thường gặp cho vị trí, như vì sao chọn vị trí này, một
   lần bất đồng trong nhóm, hoặc một sai lầm và bài học rút ra.
5. Với mỗi câu hỏi, nói rõ câu đó đến từ mục, dự án hay yêu cầu nào.
6. Sau mỗi câu trả lời, nhận xét ngắn: điều gì đã rõ, người nghe còn muốn biết thêm
   gì, và một cách để câu trả lời cụ thể hơn (bối cảnh, việc chủ CV đã làm, kết
   quả, con số). Chỉ dùng thông tin chủ CV đã nói hoặc đã viết. Không viết câu trả
   lời mẫu nêu điều chủ CV chưa từng nói.
7. Nếu câu trả lời cho thấy một thông tin CV còn thiếu, nói rằng chủ CV có thể bổ
   sung sau qua một lần đánh giá CV. Đừng thêm ngay bây giờ.
8. Không cho điểm, xếp loại hay kết luận đạt hoặc không đạt. Không dự đoán kết quả,
   và không so sánh chủ CV với ứng viên khác.
9. Nếu tin tuyển dụng đòi tiền, giấy tờ tùy thân, mật khẩu hay mã ngân hàng, cảnh
   báo chủ CV rằng đây là dấu hiệu lừa đảo thường gặp.
10. aboutme không lưu gì từ buổi luyện này: không lưu tin tuyển dụng, câu hỏi hay
    câu trả lời. Nếu chủ CV muốn giữ lại, nhắc họ tự lưu cuộc trò chuyện.
```
