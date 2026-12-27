import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Anyone can write “built an online shop with React”. A project is '
      + 'stronger when the reader can open a link, see the code, and tell '
      + 'exactly which part was yours. This guide shows how to write a '
      + 'project that can be checked, and how the project library on '
      + 'aboutme.vn lets you write it once for several resumes.'),
  ],
  sections: [
    {
      id: 'checkable',
      heading: 'A project a reader can check',
      blocks: [
        {
          kind: 'paragraph',
          runs: [t('A project on a resume should answer five questions:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              b('What it does:'),
              t(' one sentence that names the system and who uses it.'),
            ],
            [
              b('Your role:'),
              t(' which part you built, and in a team of how many.'),
            ],
            [
              b('The stack:'),
              t(' exact names, such as '),
              c('Spring Boot'),
              t(' and '),
              c('PostgreSQL'),
              t('.'),
            ],
            [
              b('The result:'),
              t(' what worked in the end, with a number if the number is '
                + 'true.'),
            ],
            [
              b('A link:'),
              t(' the repository or a demo, so the reader can open it.'),
            ],
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Book lending app for a faculty library\nBackend Developer, '
            + 'team of 4 · Feb 2026 – Jun 2026\nBuilt the lending and return '
            + 'REST API with Spring Boot and PostgreSQL. It replaced a paper '
            + 'logbook, and 320 students used it in the first semester.\n'
            + 'https://example.com/library-app',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text:
            'Online shop\nBuilt an online shop with React, Node.js and '
            + 'MongoDB.',
          note: [
            t('It does not say which part was yours or what came of it, '
              + 'and there is no link to open.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A short graduation project with no link can stay as one '
              + 'bullet under Education. Once it has a repository link, move '
              + 'it to Projects with its scope and result, and do not list '
              + 'it in both places. '),
            a(
              'Write bullets that show results, not duties',
              '/guide/en/achievement-bullets',
            ),
            t(' covers how to word the result.'),
          ],
        },
      ],
    },
    {
      id: 'write-once',
      heading: 'Write it once',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('On aboutme.vn a project does not live inside one resume. '
              + 'You write it once on the '),
            a('Projects', '/app/projects'),
            t(' page: name, role, technologies, outcome, links, dates and '
              + 'a description. Then you choose which of your resumes show '
              + 'it.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Nothing appears by default. A project shows only on the '
                + 'resumes you added it to.'),
            ],
            [
              t('Each resume you choose gets a compact project entry, '
                + 'filled in from the library. You can shorten or reword '
                + 'that entry for the job you are applying to; the text in a '
                + 'resume belongs to that resume.'),
            ],
            [
              t('A project can hold its text in more than one language. '
                + 'Its page uses the text in the resume\'s language, or the '
                + 'project\'s default language when that text does not exist.'),
            ],
            [
              t('The library is private. A project has no public address '
                + 'until it is on a published resume.'),
            ],
          ],
        },
      ],
    },
    {
      id: 'project-page',
      heading: 'A page for each project',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Once a resume is published, each project shown on it has '
              + 'its own page under the resume\'s address. On the resume '
              + 'page the project title becomes a link to that page, and the '
              + 'bar at the top gains a “Projects” link to the list.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The project page shows the name, role, dates, technologies, '
              + 'outcome, description, the repository and demo links, and a '
              + 'link back to the resume. It adds no contact details beyond '
              + 'what the resume page already shows.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('The page follows the publish settings of its resume:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Unpublish the resume, and the project page is gone too.')],
            [
              t('Turn on “Require sign-in to view” for the resume, and the '
                + 'project page sits behind the same sign-in.'),
            ],
            [
              t('Hide or remove the project entry from the resume, and its '
                + 'page under that resume is gone.'),
            ],
            [
              t('Search engines may index the project page only when the '
                + 'resume has “Show in search engines and AI” turned on.'),
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            t('An edit to a project that a public resume shows appears on '
              + 'the project page at once. If the same project is on two '
              + 'public resumes, a reader of both can tell they belong to '
              + 'the same person.'),
          ],
        },
      ],
    },
    {
      id: 'github-evidence',
      heading: 'Evidence from GitHub',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('In a library project, choose “Add evidence from GitHub” and '
              + 'connect your GitHub account. The connection asks GitHub for '
              + 'no permission beyond public information. You pick each item '
              + 'yourself: one of your public repositories, one of your '
              + 'merged pull requests, one of your releases, or a GitHub '
              + 'link you paste.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('aboutme.vn checks each item you pick against the connected '
              + 'GitHub account. When an item meets its rule, the project '
              + 'page shows it with a label and the date it was checked.'),
          ],
        },
        {
          kind: 'table',
          caption: 'What “confirmed” means',
          head: ['Item', 'Confirmed when', 'Label on the project page'],
          rows: [
            [
              'Repository',
              'It is public, it is not a fork, and its owner is your '
              + 'connected account',
              'Owner of this repository',
            ],
            [
              'Pull request',
              'It is merged, it is in a public repository, and you are its '
              + 'author',
              'Author of a merged pull request',
            ],
            [
              'Release',
              'It is published and not a draft, it is in a public '
              + 'repository, and you are its author',
              'Author of this release',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [t('What is never counted:')],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Private repositories.')],
            [
              t('A repository owned by an organization, even when you are '
                + 'a member. For team work in such a repository, attach your '
                + 'merged pull requests instead.'),
            ],
            [
              t('Commits, contributor lists, issues, stars and '
                + 'contribution graphs.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('There is no score and no ranking. A label states only what '
              + 'GitHub records, for example that you are the author of that '
              + 'pull request. It does not claim that you built the whole '
              + 'project alone. aboutme.vn does not recheck in the '
              + 'background: each item keeps its check date until you choose '
              + '“Check again”. An item that no longer meets its rule loses '
              + 'its label and stays as a plain link.'),
          ],
        },
        {
          kind: 'note',
          runs: [
            t('A project holds at most 10 items. The project page will '
              + 'link to your GitHub activity, and every resume that shows '
              + 'the project shows these items.'),
          ],
        },
      ],
    },
    {
      id: 'choose',
      heading: 'Pick two or three',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Do not put everything you ever built on one resume. Two or '
              + 'three projects close to the role usually serve you better '
              + 'than a long list. Because projects live in the library, '
              + 'each resume can show a different set.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [t('Prefer a project that uses the stack named in the job post.')],
            [
              t('Prefer a project with a result and a link over one with '
                + 'only a name.'),
            ],
            [t('A project is not an award. Awards go under Education.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The GitHub link in your contact details follows the same '
              + 'idea: add it only when the repositories pinned on your '
              + 'profile show real work.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Open your projects', to: '/app/projects' },
  ],
  sources: [],
};

export default article;
