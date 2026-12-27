import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('A good bullet tells the reader what you got done, not only what you '
      + 'were asked to do. This guide gives one shape for every bullet, '
      + 'patterns in Vietnamese and English, and the lines to avoid.'),
  ],
  sections: [
    {
      id: 'bullet-shape',
      heading: 'The shape of a bullet',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Each bullet is one achievement, in this order: '),
            b('verb + scope + technology + result'),
            t('. The verb says what you did. The scope is the system or '
              + 'feature you worked on. The technology is what you used. The '
              + 'result is what changed afterwards.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Took part in developing the payment feature.',
          note: [
            t('It does not say which part you built, what you used, or what '
              + 'the result was.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Built the refund API in Go and PostgreSQL, handling about '
            + '2,000 refunds a month.',
          note: [
            t('The numbers here are examples. In your resume, use only '
              + 'numbers that are true.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Start with the verb. Do not use '),
              c('I'),
              t(', '),
              c('tôi'),
              t(' or '),
              c('em'),
              t(' as the subject.'),
            ],
            [
              t('Put a number in the result when the number is true and you '
                + 'are allowed to share it.'),
            ],
            [t('Keep three to five bullets per job, one or two lines each.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The same shape works for the Projects section. On aboutme.vn '
              + 'you write each project once in the '),
            a('project library', '/app/projects'),
            t(', then choose which resumes show it.'),
          ],
        },
      ],
    },
    {
      id: 'vietnamese-patterns',
      heading: 'Vietnamese patterns',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('These five patterns cover most bullets in a Vietnamese '
              + 'resume. The sentence is in Vietnamese; technology names and '
              + 'common terms such as '),
            c('microservices'),
            t(', '),
            c('pipeline'),
            t(' and '),
            c('release'),
            t(' stay in English. See '),
            a(
              'Keeping English terms in a Vietnamese resume',
              '/guide/en/english-terms',
            ),
            t('.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Five patterns with examples',
          head: ['Use it for', 'Pattern', 'Example'],
          rows: [
            [
              'The scale of a system',
              '<Động từ> <hệ thống> bằng <công nghệ>, <quy mô>',
              'Thiết kế và triển khai microservices bằng Go, xử lý 5 triệu '
              + 'request/ngày.',
            ],
            [
              'A metric that went down',
              '<Động từ> ..., giảm <chỉ số> từ A xuống B',
              'Tối ưu truy vấn PostgreSQL, giảm p99 latency từ 800 ms xuống '
              + '120 ms.',
            ],
            [
              'A metric that went up, or a time that got shorter',
              '<Động từ> ..., tăng/rút ngắn <chỉ số> X%',
              'Xây dựng pipeline CI/CD với GitHub Actions, rút ngắn thời gian '
              + 'release từ 2 giờ còn 15 phút.',
            ],
            [
              'Leading a team',
              'Dẫn dắt nhóm N người <làm gì>, <kết quả>',
              'Dẫn dắt nhóm 4 người chuyển hệ thống thanh toán lên '
              + 'Kubernetes, không gây downtime.',
            ],
            [
              'Mentoring newcomers',
              'Kèm cặp N <ai>; <kết quả>',
              'Kèm cặp 3 fresher; cả 3 làm việc độc lập được sau 2 tháng.',
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Viết unit test cho module giỏ hàng bằng Jest, nâng test '
            + 'coverage từ 45% lên 80%.',
          note: [
            t('An intern-sized example: unit tests for a cart module, with '
              + 'test coverage raised from 45% to 80%. It still has a verb, '
              + 'a scope, a technology and a result.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Numbers in a Vietnamese resume use Vietnamese separators: '),
            c('10.000'),
            t(' for ten thousand and '),
            c('1,9 giây'),
            t(' for a decimal. An English resume uses '),
            c('10,000'),
            t(' and '),
            c('1.9 s'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'english-patterns',
      heading: 'English patterns',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('The shape is the same in an English resume. Use the past '
              + 'tense for past jobs and the present tense for your current '
              + 'job: '),
            c('Built'),
            t(' and '),
            c('Maintained'),
            t(' for an old job, '),
            c('Build'),
            t(' and '),
            c('Maintain'),
            t(' for the one you have now. Start with the verb and leave out '),
            c('I'),
            t('.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Designed and deployed Go microservices handling 5 million '
                + 'requests a day.'),
            ],
            [
              t('Cut p99 latency from 800 ms to 120 ms by rewriting '
                + 'PostgreSQL queries.'),
            ],
            [
              t('Built a GitHub Actions CI/CD pipeline that took releases '
                + 'from 2 hours to 15 minutes.'),
            ],
            [
              t('Led a team of 4 moving the payment system to Kubernetes '
                + 'with zero downtime.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Do not translate your Vietnamese bullets word by word. Write '
              + 'each sentence again in English and keep the same facts and '
              + 'numbers. '),
            a(
              'Vietnamese or English: choosing your resume language',
              '/guide/en/resume-language',
            ),
            t(' explains which version to send.'),
          ],
        },
      ],
    },
    {
      id: 'weak-bullets',
      heading: 'Five weak bullets and why they fail',
      blocks: [
        {
          kind: 'table',
          caption: 'Lines to avoid',
          head: ['Weak bullet', 'Why it fails'],
          rows: [
            [
              'Took part in project development.',
              'No system, no role, no result.',
            ],
            [
              'Responsible for backend development.',
              'A duty, not an achievement.',
            ],
            [
              'Worked with many new technologies.',
              'It names nothing a reader can search for.',
            ],
            [
              'Improved system performance by 300%.',
              'No baseline, so it reads as invented.',
            ],
            [
              'Used Java, Spring, MySQL, Redis, Kafka, AWS.',
              'A skills list inside a job.',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The fix is the same every time: add the part of the shape '
              + 'that is missing. If you cannot remember the result, ask '
              + 'yourself what was different before and after your work.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Improved system performance by 300%.',
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Added a Redis cache to the product catalog API, cutting '
            + 'average response time from 600 ms to 150 ms.',
          note: [
            t('It gives the value before and after, so the reader knows what '
              + 'the number measures. Write a line like this only when you '
              + 'measured it.'),
          ],
        },
      ],
    },
    {
      id: 'confidential-numbers',
      heading: 'When numbers are confidential',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Many numbers belong to your employer and you may not publish '
              + 'them. Give a range or a relative change instead, one you '
              + 'can explain in an interview.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [c('more than 1 million users')],
            [c('cut AWS cost by about 40%')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('With no number at all, you can still state the result in '
              + 'words, such as '),
            c('with zero downtime'),
            t(' or '),
            c('all three worked on their own after two months'),
            t('.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('Never invent a number. Write only a number whose origin you '
              + 'can explain.'),
          ],
        },
      ],
    },
    {
      id: 'outsourcing-freelance',
      heading: 'Outsourcing and freelance work',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('If you work at an outsourcing company and have been through '
              + 'several client projects, still write '),
            b('one entry for your employer'),
            t('. Each project gets one bullet with its domain, market, '
              + 'length and result. Name the client by domain and market, '
              + 'not by name.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Logistics platform for a US client (1 year): built the '
            + 'shipment tracking API in Java and Spring Boot, serving about '
            + '30,000 shipments a day.',
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Dự án ngân hàng số cho khách hàng Nhật Bản (8 tháng): phát '
            + 'triển 12 màn hình mở tài khoản bằng React, qua UAT không có '
            + 'lỗi nghiêm trọng.',
        },
        {
          kind: 'paragraph',
          runs: [
            t('One entry per client can read as job-hopping, so keep the '
              + 'projects together.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Freelance work is also one entry, with '),
            c('Freelance'),
            t(' or '),
            c('Tự do'),
            t(' as the employer. Each engagement gets a bullet in the same '
              + 'form:'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Built a booking system for a private clinic (3 months) with '
            + 'Laravel and MySQL, replacing a paper appointment book.',
        },
      ],
    },
  ],
  actions: [
    { label: 'Create your resume', to: '/app/resumes' },
    { label: 'Write a project once', to: '/app/projects' },
  ],
  sources: [],
};

export default article;
