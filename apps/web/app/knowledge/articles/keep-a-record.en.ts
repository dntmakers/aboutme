import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Six months from now you will not remember the latency before and '
      + 'after your fix, or which PostgreSQL chapter you finished. A few '
      + 'lines written on the day keep those details for when you write your '
      + 'resume. Tracks on aboutme.vn is the place to write them, and only '
      + 'you can read it.'),
  ],
  sections: [
    {
      id: 'why',
      heading: 'Why a record helps',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('A good resume bullet needs a scope, a technology and a '
              + 'result. All three are details, and details fade fast. When '
              + 'you sit down to write your resume, what is left is often '
              + 'just “I worked on the payment part”.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A number on a resume must be true. If you did not write it '
              + 'down while the work was fresh, you later have two choices: '
              + 'leave the number out, or guess. Never guess.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Nov 12, 2026 · Work\nTuned the order list query\nAdded an '
            + 'index on the status and created date columns. p99 of the order '
            + 'list API went from 800 ms to 120 ms, measured on staging with '
            + '2 million rows.\nPostgreSQL',
          note: [
            t('Written the same day, so the number and how it was measured '
              + 'are still exact.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Months later this entry becomes one resume bullet: '),
            c('Cut p99 latency of the order list API from 800 ms to 120 ms '
              + 'by adding a PostgreSQL index.'),
          ],
        },
      ],
    },
    {
      id: 'what-to-write',
      heading: 'What to write',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Each entry has one of five kinds. A kind is only a label '
              + 'that helps you filter later; aboutme.vn does not check what '
              + 'you write in an entry.'),
          ],
        },
        {
          kind: 'table',
          caption: 'The five kinds of entry in Tracks',
          head: ['Kind', 'Use it for', 'Example title'],
          rows: [
            [
              'Learning',
              'A course, a book or a concept',
              'Finished the indexing chapter of PostgreSQL',
            ],
            [
              'Work',
              'Something you did in a job',
              'Rewrote the email job so it no longer sends duplicates',
            ],
            [
              'Project',
              'Progress on a side, school or open source project',
              'Added cancellation to the court booking app',
            ],
            [
              'Achievement',
              'An award, a certificate, a promotion or a talk',
              'Second prize, university student programming contest',
            ],
            [
              'Note',
              'Anything else',
              'Interview question about transactions I could not answer',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Small things are worth an entry too: a bug that took an '
              + 'afternoon to find, a merged pull request, a short talk to '
              + 'your team. You do not need to know yet which entry will '
              + 'reach your resume.'),
          ],
        },
      ],
    },
    {
      id: 'habit',
      heading: 'A two-minute habit',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('At the end of the day, or right after you finish something, '
              + 'open '),
            a('Tracks', '/app/tracks'),
            t(', choose “New entry” and fill in four things:'),
          ],
        },
        {
          kind: 'list',
          ordered: true,
          items: [
            [b('Date.'), t(' Today is filled in for you.')],
            [b('Title.'), t(' One line that says what you did or learned.')],
            [
              b('Two lines of details.'),
              t(' What you did, what came of it, and how you measured it. '
                + 'Details are plain text, and line breaks are kept.'),
            ],
            [
              b('Technologies.'),
              t(' Write each name as its own project writes it, such as '),
              c('PostgreSQL'),
              t(' or '),
              c('Spring Boot'),
              t(', so it can move into a project unchanged.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('If there is a link, such as a pull request or an article '
              + 'you read, add it to the entry; a link must start with '),
            c('https://'),
            t('. You can also attach the entry to a project that is '
              + 'already in your library.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Tracks groups entries by month, newest first. To find one '
              + 'again, filter by kind, technology or project, or type into '
              + 'the search box. Search matches the exact text you type, '
              + 'accents included.'),
          ],
        },
      ],
    },
    {
      id: 'to-project',
      heading: 'From a record to a project',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('When a few entries add up to something worth showing, move '
              + 'them into your project library. There are two ways, both in '
              + 'the menu of an entry, and both run only when you choose '
              + 'them. Nothing is copied on its own.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('Start a project from this entry.'),
              t(' A dialog fills in the project name from the entry title, '
                + 'the entry\'s technologies, and the entry text as the '
                + 'description. You can edit all of it before you create the '
                + 'project, and choose which of the entry\'s links becomes '
                + 'the repository link or the demo link. The new project is '
                + 'not shown on any resume yet.'),
            ],
            [
              b('Add to a project.'),
              t(' You pick an existing project. By default this only links '
                + 'the entry to the project. If you want, you can also add '
                + 'the technologies the project lacks, or append the entry '
                + 'text to the end of its description.'),
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            t('If the project is shown on a public resume, what you add '
              + 'appears on its project page at once. The dialog tells you '
              + 'this first, with the number of public resumes that show the '
              + 'project.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('An entry never goes straight into a resume. The path is '
              + 'entry, then project, then resume: you choose which resumes '
              + 'show a project on the Projects page, as '),
            a('Turn projects into proof', '/guide/en/projects-as-proof'),
            t(' explains. A link in an entry is not evidence either. '
              + 'aboutme.vn does not check it, and a confirmed label on a '
              + 'project page comes only from GitHub evidence.'),
          ],
        },
      ],
    },
    {
      id: 'private',
      heading: 'Private by design',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Tracks are stored in your account, and only you can read '
              + 'them. They have no public page and no share link, and they '
              + 'never appear on a resume or on the Community page. So you '
              + 'can write about unfinished work too.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('An AI assistant you connected cannot read your tracks '
                + 'unless you grant it the permission to read tracks. With '
                + 'that permission it reads every entry, and what it reads '
                + 'goes to the assistant\'s provider.'),
            ],
            [
              t('Writing is a separate permission. An entry an assistant '
                + 'writes is saved at once and marked “By an assistant”.'),
            ],
            [
              t('An entry you delete is deleted at once and cannot be '
                + 'restored; system backups expire after 30 days.'),
            ],
            [
              t('Tracks are in your data export and are deleted with your '
                + 'account.'),
            ],
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Open your tracks', to: '/app/tracks' },
  ],
  sources: [],
};

export default article;
