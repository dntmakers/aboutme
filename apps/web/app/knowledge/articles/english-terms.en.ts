import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Vietnamese developers read and talk about technology in English. So a '
      + 'Vietnamese resume should keep the sentence in Vietnamese and the '
      + 'technical term in English, instead of translating everything or '
      + 'dropping in English words at random.'),
  ],
  sections: [
    {
      id: 'why-not-translate',
      heading: 'Why translating every term hurts',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('Here is one piece of work written three ways:')],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Xây dựng REST API cho hệ thống đặt vé bằng Node.js và '
            + 'PostgreSQL, phục vụ 20.000 request/ngày.',
          note: [
            t('A Vietnamese sentence with English terms. It names the '
              + 'system, the technology and the scale.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Xây dựng giao diện lập trình ứng dụng kiểu REST cho hệ thống '
            + 'đặt vé bằng Node.js và PostgreSQL, phục vụ 20.000 yêu cầu mỗi '
            + 'ngày.',
          note: [
            t('Over-translated. “Giao diện lập trình ứng dụng” is correct '
              + 'Vietnamese for “application programming interface”, but '
              + 'readers and search tools usually look for “API”. The same '
              + 'goes for “yêu cầu” in place of “request”.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Em có join team làm API booking, deploy lên server và fix '
            + 'bug cho team.',
          note: [
            t('English words dropped into casual speech. It uses a personal '
              + 'pronoun, names no technology and has no result.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A resume that translates every term usually reads as stiff '
              + 'and is harder to find by keyword. The better choice is in '
              + 'between: the sentence is Vietnamese, and the technical '
              + 'names are English.'),
          ],
        },
      ],
    },
    {
      id: 'keep-in-english',
      heading: 'Keep in English',
      blocks: [
        {
          kind: 'table',
          caption: 'Groups of words to keep in English',
          head: ['Group', 'Examples'],
          rows: [
            [
              'Job titles',
              'Backend Developer, Senior Software Engineer, DevOps Engineer, '
              + 'QA Engineer, Automation Tester, BrSE, Tech Lead, Engineering '
              + 'Manager',
            ],
            ['Levels', 'Intern, Fresher, Junior, Middle, Senior'],
            [
              'Languages and frameworks',
              'Go, Java, Python, TypeScript, Node.js, React, Vue.js, Next.js, '
              + 'Spring Boot, .NET, Flutter, Kotlin, Swift',
            ],
            [
              'Data, cloud and tooling',
              'PostgreSQL, MySQL, Redis, Kafka, Docker, Kubernetes, '
              + 'Terraform, AWS, Google Cloud, Azure, GitHub Actions, GitLab '
              + 'CI, Jira',
            ],
            [
              'Practice names',
              'CI/CD, REST API, gRPC, microservices, unit test, code review, '
              + 'design system, A/B test, on-call, Scrum, Agile',
            ],
            [
              'Work nouns that developers say in English',
              'deploy, refactor, release, hotfix, scale, cache, request, '
              + 'latency, sprint, backlog',
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            c('Middle'),
            t(' is common in Vietnamese job posts but is rarely used abroad. '
              + 'In an English resume for a foreign employer, it is better '
              + 'to write the title without it.'),
          ],
        },
      ],
    },
    {
      id: 'write-in-vietnamese',
      heading: 'Write in Vietnamese',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('The rest of the sentence is Vietnamese:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('The sentence itself:'),
              t(' verbs, connectors and the result.'),
            ],
            [
              b('Action verbs that have a natural Vietnamese word:'),
              t(' thiết kế (design), xây dựng (build), phát triển (develop), '
                + 'triển khai (deploy), tối ưu (optimize), tự động hóa '
                + '(automate), chuyển đổi (migrate), dẫn dắt (lead), kèm cặp '
                + '(mentor), giảm (reduce), tăng (increase), rút ngắn '
                + '(shorten).'),
            ],
            [
              b('The business domain:'),
              t(' thanh toán (payments), thương mại điện tử (e-commerce), '
                + 'ngân hàng số (digital banking), bảo hiểm (insurance). '
                + 'Logistics is a familiar loan word, so keep it.'),
            ],
            [
              b('Units and counts:'),
              t(' triệu (million), nghìn (thousand), người dùng (users), '
                + 'giao dịch (transactions), ngày (day), tháng (month).'),
            ],
            [
              b('Numbers:'),
              t(' use Vietnamese separators, '),
              c('10.000'),
              t(' for ten thousand and '),
              c('1,9 giây'),
              t(' for a decimal. An English resume uses '),
              c('10,000'),
              t(' and '),
              c('1.9 s'),
              t('.'),
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Tự động hóa quy trình release bằng GitHub Actions, rút ngắn '
            + 'mỗi lần deploy từ 40 phút còn 8 phút.',
          note: [
            t('A Vietnamese verb starts the sentence. Inside it, “release” '
              + 'and “deploy” are work nouns, so they stay in English.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Automate quy trình phát hành bằng GitHub Actions, reduce '
            + 'thời gian triển khai từ 40 phút còn 8 phút.',
          note: [
            t('The wrong way round: the verbs that have a Vietnamese word '
              + 'are in English, and the nouns “release” and “deploy” are '
              + 'translated.'),
          ],
        },
      ],
    },
    {
      id: 'exact-names',
      heading: 'Spell names as their projects do',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Write each technology name exactly as its own project writes '
              + 'it. Job posts spell names the same way, so the correct '
              + 'spelling helps your keywords match when someone searches.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Names that are often misspelled',
          head: ['Write', 'Do not write'],
          rows: [
            ['Node.js', 'NodeJS, node'],
            ['PostgreSQL', 'Postgre'],
            ['JavaScript', 'Javascript'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('When a name has a short form, give the full name with the '
              + 'short form the first time, such as '),
            c('Kubernetes (K8s)'),
            t('. After that, use either form.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('If you are not sure, open the project\'s own site and copy '
              + 'the spelling from there. See also '),
            a('What an ATS reads in your resume', '/guide/en/ats-basics'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'titles-and-headlines',
      heading: 'Titles and headlines',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('The headline sits under your name. It holds your job title '
              + 'and three or four core skills. A technical job title stays '
              + 'in English in both the Vietnamese and the English resume.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Four sample headlines',
          head: ['Vietnamese resume', 'English resume'],
          rows: [
            [
              'Backend Developer · Go, PostgreSQL, Kafka',
              'Backend Developer · Go, PostgreSQL, Kafka',
            ],
            [
              'Senior Frontend Engineer · React, Next.js',
              'Senior Frontend Engineer · React, Next.js',
            ],
            [
              'BrSE · JLPT N2, Java, dự án Nhật Bản',
              'Bridge Software Engineer · JLPT N2, Java',
            ],
            [
              'Fresher Java Developer · Spring Boot',
              'Entry-level Java Developer · Spring Boot',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Keep the level the same in both versions. '),
            c('Fresher'),
            t(' becomes '),
            c('Entry-level'),
            t(', never '),
            c('Junior'),
            t(', because a different level is a different claim.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Kỹ sư Frontend cấp cao',
          note: [
            t('This is “Senior Frontend Engineer” translated into '
              + 'Vietnamese. A recruiter who searches for “Senior Frontend” '
              + 'may not find it, and Vietnamese job posts usually use the '
              + 'English title.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Lập trình viên đam mê công nghệ, ham học hỏi',
          note: [
            t('It means “a developer who loves technology and is eager to '
              + 'learn”. It says nothing that a reader can check.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('There is an exception. A title outside engineering, or a role '
              + 'at a state employer that uses an official Vietnamese title '
              + 'such as '),
            c('Chuyên viên Công nghệ thông tin'),
            t(', is usually better written in Vietnamese.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('On aboutme.vn, this line is the Headline field under Personal '
              + 'details.'),
          ],
        },
      ],
    },
    {
      id: 'no-pronouns',
      heading: 'No pronouns: start with the verb',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Start each bullet with the verb. Do not use '),
            c('tôi'),
            t(', '),
            c('em'),
            t(' or '),
            c('I'),
            t(' as the subject.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Em đã tham gia viết unit test cho module thanh toán.',
          note: [
            t('It starts with the pronoun “em”, and “tham gia” (took part '
              + 'in) does not say what you did.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Viết unit test cho module thanh toán bằng Jest, nâng test '
            + 'coverage từ 45% lên 80%.',
          note: [
            t('It starts with the verb, names the technology and gives a '
              + 'result.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('To learn how to write each bullet so that it shows a result, '
              + 'read '),
            a(
              'Write bullets that show results, not duties',
              '/guide/en/achievement-bullets',
            ),
            t('.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Create your resume', to: '/app/resumes' },
    { label: 'See templates', to: '/templates' },
  ],
  sources: [
    { label: 'Node.js official site', href: 'https://nodejs.org/' },
    { label: 'PostgreSQL official site', href: 'https://www.postgresql.org/' },
    { label: 'Kubernetes official site', href: 'https://kubernetes.io/' },
  ],
};

export default article;
