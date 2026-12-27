import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Dates, employer names, language scores and degrees are small details, '
      + 'but when one is written loosely the reader has to guess. This guide '
      + 'goes through each kind, with lines to write and lines to avoid.'),
  ],
  sections: [
    {
      id: 'dates',
      heading: 'Dates',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('On aboutme.vn, every work or education entry has its own '
              + 'start date and end date fields. The resume prints dates '
              + 'from those fields, so do not type a date into the '
              + 'description. Set the date format to match the resume '
              + 'language:'),
          ],
        },
        {
          kind: 'table',
          caption: 'Date format by resume language',
          head: ['Resume language', 'Date format', 'Prints as'],
          rows: [
            ['Vietnamese', 'MM/YYYY', '03/2022 – Hiện tại'],
            ['English', 'Mon YYYY', 'Mar 2022 – Present'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('On a Vietnamese resume, '),
            c('Mon YYYY'),
            t(' prints '),
            c('thg 3 2022'),
            t('. That is correct, but it is usually less common than '),
            c('03/2022'),
            t('. For a job you still have, choose '),
            b('Present'),
            t(' instead of an end date: the resume prints '),
            c('Hiện tại'),
            t(' or '),
            c('Present'),
            t(' to match its language. Use year-only dates only for '
              + 'education, once you have a long career.'),
          ],
        },
        { kind: 'paragraph', runs: [t('Three hand-typed forms to avoid:')] },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Từ tháng 3 năm 2022 đến nay\n2022-03 ~ now\n3/22 - nay',
        },
        { kind: 'example', verdict: 'good', text: 'Mar 2022 – Present' },
      ],
    },
    {
      id: 'places-employers',
      heading: 'Places and employers',
      blocks: [
        { kind: 'paragraph', runs: [t('Write the city, then the country.')] },
        {
          kind: 'table',
          caption: 'How to write a place',
          head: ['Vietnamese', 'English'],
          rows: [
            ['Hà Nội, Việt Nam', 'Hanoi, Vietnam'],
            ['TP. Hồ Chí Minh, Việt Nam', 'Ho Chi Minh City, Vietnam'],
            ['Đà Nẵng, Việt Nam', 'Da Nang, Vietnam'],
            ['Làm việc từ xa', 'Remote'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('In the contact line at the top, the district or city is '
              + 'enough, such as '),
            c('Cầu Giấy, Hà Nội'),
            t('. A full street address adds nothing for the reader and '
              + 'exposes where you live, so leave it out. For a remote role '
              + 'with a foreign employer, add your time zone: '),
            c('Ho Chi Minh City, Vietnam (UTC+7)'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Use the employer name people know. The legal form ('),
            c('Công ty CP'),
            t(', '),
            c('Công ty TNHH'),
            t(', '),
            c('JSC'),
            t(', '),
            c('Co., Ltd.'),
            t(') is optional.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('When you may not name the employer, describe it in the '
              + 'employer field, with enough for the reader to see its size '
              + 'and domain:'),
          ],
        },
        {
          kind: 'table',
          caption: 'Describing an employer you cannot name',
          head: ['Vietnamese', 'English'],
          rows: [
            ['Công ty fintech khởi nghiệp', 'A fintech startup'],
            [
              'Công ty thương mại điện tử (500 nhân sự)',
              'An e-commerce company (500 staff)',
            ],
            [
              'Công ty outsourcing phần mềm thị trường Nhật',
              'A Japan-focused software outsourcing company',
            ],
            ['Ngân hàng thương mại cổ phần', 'A joint-stock commercial bank'],
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Công ty X\nConfidential\n***',
          note: [t('These tell the reader nothing about size or domain.')],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A job shorter than a year, or a gap longer than three months, '
              + 'should carry a short and honest reason in that entry: '),
            c('(6-month project contract)'),
            t(', '),
            c('(company restructuring)'),
            t('. Recruiters in Vietnam often watch for job-hopping, so a '
              + 'short stay with no explanation can get a resume rejected at '
              + 'screening.'),
          ],
        },
      ],
    },
    {
      id: 'languages',
      heading: 'Languages',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Put the test and the score in the name of the language entry. '
              + 'The '),
            b('Level'),
            t(' field only draws a visual scale, and an ATS does not read '
              + 'that drawing.'),
          ],
        },
        {
          kind: 'table',
          caption: 'How to write a language',
          head: ['Vietnamese resume', 'English resume'],
          rows: [
            ['Tiếng Anh (IELTS 7.0)', 'English (IELTS 7.0)'],
            ['Tiếng Anh (TOEIC 850)', 'English (TOEIC 850)'],
            ['Tiếng Nhật (JLPT N2)', 'Japanese (JLPT N2)'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('The scales, as the test owners state them:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('TOEIC Listening and Reading'),
              t(': a total of 10 to 990 points (ETS).'),
            ],
            [
              b('IELTS'),
              t(': bands from 0 to 9, in whole and half bands (IELTS).'),
            ],
            [
              b('JLPT'),
              t(': five levels; N5 is the easiest and N1 the hardest (JLPT).'),
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Tiếng Anh: Khá\nEnglish: Good',
          note: [t('Give the score when you have one.')],
        },
        {
          kind: 'paragraph',
          runs: [t('With no test, describe how you use the language:')],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'English (reading technical documentation, weekly meetings '
            + 'with a client in Singapore)',
        },
        {
          kind: 'paragraph',
          runs: [
            t('Japanese matters for Japan-facing outsourcing companies and '
              + 'BrSE roles, which usually ask for JLPT N2 or N1. State your '
              + 'current level honestly: '),
            c('JLPT N3, studying for N2'),
            t(' is better than an unexplained '),
            c('Japanese: good'),
            t('.'),
          ],
        },
      ],
    },
    {
      id: 'education',
      heading: 'Education',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('The degree and the school are separate fields. In the degree '
              + 'field, write the degree type, then the major.'),
          ],
        },
        {
          kind: 'table',
          caption: 'A degree and a school (the school is fictional)',
          head: ['Field', 'Vietnamese', 'English'],
          rows: [
            [
              'Degree',
              'Kỹ sư Công nghệ Thông tin',
              'Bachelor of Engineering in Information Technology',
            ],
            [
              'School',
              'Trường Đại học Kỹ thuật Sông Hồng',
              'Song Hong University of Technology',
            ],
            [
              'Degree',
              'Cử nhân Khoa học Máy tính',
              'Bachelor of Science in Computer Science',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('In an English resume, use the school’s official English name, '
              + 'as printed on its website. A '),
            c('Kỹ sư'),
            t(' degree is commonly written as '),
            c('Bachelor of Engineering'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('New graduates and interns list the GPA with its scale: '),
            c('GPA 3.4/4'),
            t(' or '),
            c('GPA 8.2/10'),
            t('. In English, give the number, not a translated rank. List '
              + 'the GPA when your degree classification is Khá or better. '
              + 'After about two years of work you can drop it for a product '
              + 'company or a foreign employer; keep it for a bank or a '
              + 'state employer, which often still asks.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('For awards, a new graduate should keep one or two, written as '
              + 'bullets inside the education entry, beside the GPA. A merit '
              + 'scholarship received in several semesters counts as one '
              + 'award; state the number of semesters. Give each prize its '
              + 'rank and scope:'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Second prize, university student programming contest\nMerit '
            + 'scholarship, 4 semesters',
        },
        {
          kind: 'paragraph',
          runs: [
            t('With three or more different awards, or one whose name '
              + 'matters for the role, you can move them to a separate '
              + 'Awards section and not repeat them under education.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A short graduation project can also be an education bullet, '
              + 'with its score when you have one: '),
            c('Graduation project (9.2/10): ...'),
            t('. A project with a repository link belongs under Projects '
              + 'instead, with its scope and result, and is not repeated '
              + 'under education. '),
            a('Turn projects into proof', '/guide/en/projects-as-proof'),
            t(' shows how to write one.'),
          ],
        },
      ],
    },
    {
      id: 'certificates-links',
      heading: 'Certificates and links',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Write each certificate’s official English title, also in a '
              + 'Vietnamese resume:'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [c('AWS Certified Solutions Architect – Associate')],
            [c('Certified Kubernetes Administrator (CKA)')],
            [c('ISTQB Certified Tester Foundation Level')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The issuer and the month have their own fields; do not type '
              + 'them into the title. A certificate for finishing an online '
              + 'course usually carries less weight than a proctored exam, '
              + 'so list one only when it fills a real gap. For someone with '
              + 'no work history, an online certificate that matches the '
              + 'target stack fills that gap; drop it once a job or a '
              + 'stronger project takes its place.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Links go in the contact details, each with its type: GitHub, '
              + 'LinkedIn or Website. Link a GitHub profile only when its '
              + 'pinned repositories show real work. A personal blog or talk '
              + 'slides go under Website or a project link. Leave out '
              + 'Facebook.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Zalo follows the resume language. In a Vietnamese resume, if '
              + 'you use Zalo and want recruiters to reach you there, add a '
              + 'contact detail of the Custom type with the label '),
            c('Zalo'),
            t('. Write '),
            c('cùng số'),
            t(' (same number) only when it points to the phone number shown '
              + 'on the resume; otherwise give the number you agree to '
              + 'share. The English version leaves this line out, so the '
              + 'header holds only phone, email and professional links.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('This is an editorial choice. It does not mean that readers of '
              + 'English resumes never use Zalo, or that every candidate '
              + 'must have it.'),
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
    {
      label: 'ETS: TOEIC Listening and Reading Test',
      href: 'https://www.eu.ets.org/toeic/about/listening-reading.html',
    },
    {
      label: 'IELTS: IELTS scoring in detail',
      href: 'https://ielts.org/take-a-test/your-results/ielts-scoring-in-detail',
    },
    {
      label: 'JLPT: N1 to N5, summary of linguistic competence required for '
        + 'each level',
      href: 'https://www.jlpt.jp/e/about/levelsummary.html',
    },
  ],
};

export default article;
