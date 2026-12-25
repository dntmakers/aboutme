import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('An ATS (applicant tracking system) is the software an employer uses '
      + 'to receive and filter applications. It does not see your resume the '
      + 'way you do: what it takes out is text. This guide covers that text '
      + 'and how to keep it readable.'),
  ],
  sections: [
    {
      id: 'what-a-parser-gets',
      heading: 'What a parser gets',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('When you apply through a job portal, a parser takes the plain '
              + 'text out of your file in reading order: the header first, '
              + 'then the content. On a two-column resume, the sidebar may '
              + 'be read after the main column. Names, job titles, section '
              + 'headings, dates and sentences stay.'),
          ],
        },
        { kind: 'paragraph', runs: [t('Anything that is not text is lost:')] },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Level bars or dots for skills and languages.')],
            [t('Icons.')],
            [t('Colors.')],
            [t('The photo.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Each system reads in its own way. For example, the support '
              + 'pages of Greenhouse, an ATS vendor, say that its software '
              + 'scans an uploaded resume and fills in the fields it '
              + 'detects. The same page says that a resume uploaded as an '
              + 'image instead of a document, or a complex resume with '
              + 'tables, headers and footers, may be parsed only in part or '
              + 'not at all; the recruiter then has to enter the details by '
              + 'hand.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('This guide gives no rate of resumes rejected by an ATS, '
              + 'because we have no first-party source for such numbers.'),
          ],
        },
      ],
    },
    {
      id: 'six-habits',
      heading: 'Six habits that keep text readable',
      blocks: [
        {
          kind: 'list',
          ordered: true,
          items: [
            [
              t('Use common section headings such as '),
              c('Experience'),
              t(', '),
              c('Skills'),
              t(' and '),
              c('Education'),
              t('. '),
              a(
                'Which sections a tech resume needs',
                '/guide/en/resume-sections',
              ),
              t(' has the full list.'),
            ],
            [
              t('Put every skill in text. A level bar with no name means '
                + 'nothing to a parser.'),
            ],
            [
              t('Spell keywords exactly as job posts do: '),
              c('Node.js'),
              t(', '),
              c('PostgreSQL'),
              t(', '),
              c('Kubernetes'),
              t(', '),
              c('CI/CD'),
              t(', '),
              c('React Native'),
              t('. Repeat the main ones inside your '),
              a('bullets', '/guide/en/achievement-bullets'),
              t(', where they show real use.'),
            ],
            [
              t('Keep full Vietnamese diacritics. Text without them can read '
                + 'as careless, and a search for '),
              c('Hà Nội'),
              t(' may not match '),
              c('Ha Noi'),
              t('.'),
            ],
            [
              t('Do not use emoji, symbols typed as bullets, or decorated '
                + 'capitals such as '),
              c('★ EXPERIENCE ★'),
              t('.'),
            ],
            [
              t('Keep dates in date fields and contact data in contact '
                + 'fields. See '),
              a(
                'Dates, education, languages and certificates',
                '/guide/en/entry-details',
              ),
              t('.'),
            ],
          ],
        },
      ],
    },
    {
      id: 'skills-as-text',
      heading: 'Skills as text',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Each skill is one exact technology name, in its own entry.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Go\nPostgreSQL\nKafka\nDocker\nKubernetes',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Backend (Go/Java/Node...)\nAll kinds of databases\nTeamwork '
            + 'skills',
          note: [
            t('The first two put several things in one entry and name '
              + 'nothing exact. The last one does not belong in a technical '
              + 'skills list.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A level bar is a drawing. A parser skips it and reads only '
              + 'the text of the entry. If your template shows levels, set '
              + 'them from 1 (used in one project) to 5 (daily use, could '
              + 'mentor others). If you are not sure, leave the level empty '
              + 'rather than guess.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The same goes for languages: put the test score in the entry '
              + 'name, such as '),
            c('English (IELTS 7.0)'),
            t(', and do not rely on the level scale.'),
          ],
        },
      ],
    },
    {
      id: 'check-your-resume',
      heading: 'Check your own resume',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('On aboutme.vn, the page of every template that has a sample '
              + 'resume has a tab named '),
            b('What an ATS reads'),
            t('. It shows the plain text a parser gets from the sample: the '
              + 'header, the main column, then the sidebar, with each '
              + 'section heading in capitals. Level bars, icons, colors and '
              + 'the photo are gone.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The tab reads the sample, not your resume. Use it to see the '
              + 'order a template is read in before you choose it. On a '
              + 'two-column template, the page notes that the sidebar may be '
              + 'read after the main column and suggests the one-column '),
            a('ATS Plain', '/templates/ats-plain'),
            t(' template for online portals.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('Then check your own resume against what the tab keeps:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Every section heading is a common one.')],
            [
              t('Job titles, employer names and dates sit in their own '
                + 'fields.'),
            ],
            [
              t('Every skill and language has a name in text; a language '
                + 'carries its test score in the name.'),
            ],
            [
              t('No information exists only as a picture: not in a level '
                + 'bar, an icon or a photo.'),
            ],
          ],
        },
      ],
    },
  ],
  actions: [{ label: 'See what an ATS reads on a template', to: '/templates' }],
  sources: [
    {
      label: 'Greenhouse Support: Unsuccessful resume parse',
      href: 'https://support.greenhouse.io/hc/en-us/articles/200989175-Unsuccessful-resume-parse',
    },
  ],
};

export default article;
