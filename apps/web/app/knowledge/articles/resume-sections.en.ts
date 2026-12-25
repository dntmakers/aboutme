import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('A tech resume does not need many sections. It needs the right '
      + 'sections under the names people expect. Recruiters scan by heading, '
      + 'and an applicant tracking system (ATS) looks for the same headings.'),
  ],
  sections: [
    {
      id: 'common-headings',
      heading: 'The headings recruiters and parsers look for',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Use the common headings below. Take the column that matches '
              + 'your resume language, and do not combine the two.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Ten common headings',
          head: ['Vietnamese', 'English', 'What it holds'],
          rows: [
            [
              'Giới thiệu or Tóm tắt',
              'Summary',
              'Two or three lines: your role, years of experience and '
              + 'strengths',
            ],
            [
              'Mục tiêu nghề nghiệp',
              'Objective',
              'For freshers and interns only',
            ],
            ['Kinh nghiệm làm việc', 'Experience', 'Your jobs, newest first'],
            [
              'Dự án',
              'Projects',
              'Side projects, open source work or a graduation project',
            ],
            ['Kỹ năng', 'Skills', 'Exact technology names'],
            ['Học vấn', 'Education', 'Your degree and school'],
            [
              'Chứng chỉ',
              'Certifications',
              'Cloud, testing, security and project management certificates',
            ],
            [
              'Ngoại ngữ',
              'Languages',
              'English and Japanese, with test scores',
            ],
            [
              'Giải thưởng',
              'Awards',
              'With three or more awards, or one whose name matters for the '
              + 'role',
            ],
            ['Hoạt động', 'Activities', 'Clubs, volunteering and talks'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The first two rows are the same opening section. People with '
              + 'work experience use Summary. Objective is only for freshers '
              + 'and interns.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('You do not need all ten sections. For example, a fresher with '
              + 'one or two awards should list them under Education instead '
              + 'of opening an Awards section.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('In the aboutme.vn editor, a heading is the name of its '
              + 'section, and you can edit it. Awards and Activities are '
              + 'custom sections: add a custom section and name it as in the '
              + 'table.'),
          ],
        },
      ],
    },
    {
      id: 'section-order',
      heading: 'An order that works',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('For someone with work experience, this order is usually easy '
              + 'to read:'),
          ],
        },
        {
          kind: 'list',
          ordered: true,
          items: [
            [t('Summary')],
            [t('Experience')],
            [t('Projects')],
            [t('Skills')],
            [t('Education')],
            [t('The rest: Certifications, Languages, Awards, Activities')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Freshers and interns do not have much experience to put '
              + 'first, so they should move Education and Projects up, right '
              + 'after Objective. See also '),
            a(
              'Your first resume with no work experience',
              '/guide/en/first-resume',
            ),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('Inside Experience, the newest job always comes first.')],
        },
        {
          kind: 'paragraph',
          runs: [
            t('In the aboutme.vn editor, you can move a section up or down '
              + 'at any time, so write the content first and arrange it '
              + 'later.'),
          ],
        },
      ],
    },
    {
      id: 'contact-header',
      heading: 'Contact details are not a section',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Your name, headline, email, phone, city, GitHub, LinkedIn and '
              + 'website go in the header at the top of the page, under your '
              + 'name. They do not form a section with its own heading. In '
              + 'the aboutme.vn editor, you enter them under Personal '
              + 'details.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Nguyễn Văn A\n'
            + 'Backend Developer · Go, PostgreSQL, Kafka\n'
            + 'nguyenvana@example.com · +84 90 000 0123 · Hanoi, Vietnam\n'
            + 'https://example.com/nguyenvana',
          note: [
            t('The headline holds the job title and three or four core '
              + 'skills. The contact details fit on one line.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('Location:'),
              t(' give only the city or district, such as '),
              c('Cầu Giấy, Hà Nội'),
              t('. A full street address does not help the reader, and it '
                + 'exposes where you live.'),
            ],
            [
              b('Phone:'),
              t(' use only digits, spaces and '),
              c('+'),
              t(', so the reader can tap the number to call.'),
            ],
            [
              b('GitHub:'),
              t(' link your profile only when its pinned repositories show '
                + 'real work.'),
            ],
            [
              b('A personal blog or talk slides:'),
              t(' add them as a website.'),
            ],
            [b('Facebook:'), t(' leave it out.')],
          ],
        },
      ],
    },
    {
      id: 'leave-out',
      heading: 'What to leave out',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('Always leave out these four details, wherever you apply:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Gender')],
            [t('Marital status')],
            [t('Hometown')],
            [t('ID number (CCCD)')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('A photo and a birth year depend on the employer:')],
        },
        {
          kind: 'table',
          caption: 'Photo and birth year by employer',
          head: ['Employer', 'Photo and birth year'],
          rows: [
            [
              'A product company, a foreign employer, or any English resume',
              'Leave both out',
            ],
            [
              'A local company, an SME, a bank or a state employer',
              'May be expected: a plain headshot and a birth year',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('For the second group, a resume without a photo and a birth '
              + 'year can read as incomplete.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('aboutme.vn has no date of birth field. If you need one, add a '
              + 'contact detail of the Custom type and label it '),
            c('Năm sinh'),
            t(' (birth year). The photo is optional too: you can upload or '
              + 'delete it at any time.'),
          ],
        },
      ],
    },
    {
      id: 'heading-examples',
      heading: 'Good and invented headings',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('A heading is not the place to be creative. An invented or '
              + 'decorated heading slows the reader and can hide the section '
              + 'from an ATS.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Kinh nghiệm làm việc\n'
            + 'Experience\n'
            + 'Kỹ năng',
          note: [
            t('These are the exact words that readers and an ATS look for.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Hành trình sự nghiệp của tôi\n'
            + 'My Journey\n'
            + '★ KINH NGHIỆM ★',
          note: [
            t('The first two are invented, so the reader has to guess what '
              + 'is below them. The third adds decoration and capital '
              + 'letters to the word for Experience.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('To see these sections on a complete resume page, open a '
              + 'template that has a sample in the '),
            a('template library', '/templates'),
            t('. Samples come in Vietnamese and English, and the '),
            b('What an ATS reads'),
            t(' tab shows the text that an ATS reads, in order. See also '),
            a('What an ATS reads in your resume', '/guide/en/ats-basics'),
            t('.'),
          ],
        },
      ],
    },
  ],
  actions: [{ label: 'See templates', to: '/templates' }],
  sources: [],
};

export default article;
