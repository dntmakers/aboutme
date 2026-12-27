import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Choose the language before you write the first line. The simplest '
      + 'rule is usually to match the job post: an English post gets an '
      + 'English resume, and a Vietnamese post gets a Vietnamese resume that '
      + 'keeps its English technical terms.'),
  ],
  sections: [
    {
      id: 'one-language',
      heading: 'One resume, one language',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Write each resume in one language. Do not put a Vietnamese '
              + 'version and an English version on the same page, and do not '
              + 'write every line twice.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A page in two languages is usually almost twice as long and '
              + 'says nothing new, so the reader has to skip half of it. A '
              + 'combined heading such as '),
            c('Kinh nghiệm làm việc / Work Experience'),
            t(' is also no longer one of the common headings that recruiters '
              + 'and an applicant tracking system (ATS) look for, so an ATS '
              + 'can miss the section.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Kinh nghiệm làm việc / Work Experience\n'
            + 'Phát triển API thanh toán / Developed payment APIs',
          note: [
            t('Every point appears twice, and the heading is no longer a '
              + 'standard heading.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Kinh nghiệm làm việc\n'
            + 'Xây dựng API thanh toán bằng Go và PostgreSQL, xử lý 200.000 '
            + 'giao dịch/ngày.',
          note: [
            t('One language. Technology names stay in English inside the '
              + 'Vietnamese sentence.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('One language does not mean translating every term. A '
              + 'Vietnamese resume still keeps job titles and technology '
              + 'names in English; see '),
            a(
              'Keeping English terms in a Vietnamese resume',
              '/guide/en/english-terms',
            ),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('On aboutme.vn, each resume has one language. The language is '
              + 'set when you create the resume, and you can change it in '
              + 'the editor. It sets the date words, such as '),
            c('Hiện tại'),
            t(' or '),
            c('Present'),
            t(', and the labels on the public page. aboutme.vn does not '
              + 'translate your content.'),
          ],
        },
      ],
    },
    {
      id: 'match-the-job-post',
      heading: 'Match the job post',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Write your resume in the language of the job post. This is '
              + 'usually the simplest way to choose. The table lists five '
              + 'common situations.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Language by employer',
          head: ['Situation', 'Write'],
          rows: [
            ['A product company whose job post is in English', 'Fully English'],
            [
              'A foreign employer, a remote role, or a team that works in '
              + 'English',
              'Fully English',
            ],
            [
              'A local company or SME whose job post is in Vietnamese',
              'Vietnamese with English terms',
            ],
            [
              'A state-owned or government-linked employer, or a state bank',
              'Vietnamese with English terms',
            ],
            [
              'A Japan-facing outsourcing company or a BrSE role',
              'Match the job post; list your JLPT level under Languages',
            ],
          ],
        },
        {
          kind: 'note',
          runs: [
            t('A Japanese-format resume (履歴書, rirekisho) is a different '
              + 'document, and this article does not cover it.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('If you apply to both kinds of employer, do not try to write '
              + 'one resume for all of them. Keep two versions.'),
          ],
        },
      ],
    },
    {
      id: 'keep-both-versions',
      heading: 'Keeping both versions',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Two versions are two separate resumes about the same person '
              + 'and the same career: the same employers, the same dates and '
              + 'the same numbers. An aboutme.vn account holds up to three '
              + 'resumes, so a Vietnamese and an English version use two of '
              + 'them.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Keep the level the same in both versions. '),
            c('Fresher'),
            t(' in the Vietnamese version becomes '),
            c('Entry-level'),
            t(' in the English version, not '),
            c('Junior'),
            t(', because a different level is a different claim.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Write the English version in English. Do not translate it '
              + 'word by word. Here is one achievement written for each '
              + 'version:'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Xây dựng API đặt lịch bằng Node.js và PostgreSQL, phục vụ '
            + 'hơn 10.000 lượt đặt mỗi tháng.',
          note: [
            t('Vietnamese version: a Vietnamese verb comes first, and the '
              + 'number is written 10.000.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Built a booking API with Node.js and PostgreSQL that serves '
            + 'over 10,000 bookings a month.',
          note: [
            t('English version: the sentence is rebuilt the way English says '
              + 'it, and the number is written 10,000.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('To avoid typing everything again, open the menu of a resume '
              + 'in your resume list and choose '),
            b('Create the English version'),
            t(' or '),
            b('Create the Vietnamese version'),
            t('. aboutme.vn creates a new, unpublished resume and leaves the '
              + 'original unchanged. You need a free place for it: if you '
              + 'already have three resumes, delete one first.'),
          ],
        },
        {
          kind: 'table',
          caption: 'What the new version copies and what it leaves to you',
          head: ['Part of the resume', 'In the new version'],
          rows: [
            [
              'Sections, entries, the dates you entered, layout',
              'Copied as they are',
            ],
            [
              'Section headings',
              'Changed to the standard heading in the other language; a '
              + 'heading outside the standard list is kept for you to read '
              + 'again',
            ],
            [
              'Date format',
              'MM/YYYY in the Vietnamese version, Mon YYYY in the English '
              + 'version',
            ],
            ['Photo', 'Not copied'],
            [
              'Custom contact lines labelled Date of birth, Birth year or '
              + 'Zalo',
              'Left off the English version',
            ],
            [
              'Wording: summary, bullets, descriptions',
              'Stays in the original language; you rewrite it',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('aboutme.vn does not translate for you. After the copy is '
              + 'made, rewrite each sentence, change the number format, and '
              + 'add the photo again if the Vietnamese version needs one. '
              + 'You can also ask an AI assistant that you have '),
            a('connected to aboutme.vn', '/guide/mcp'),
            t(' to rewrite the sentences. The assistant cannot publish the '
              + 'resume.'),
          ],
        },
      ],
    },
    {
      id: 'what-changes',
      heading: 'What changes with the language',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Besides the wording, a few small details change with the '
              + 'resume language.'),
          ],
        },
        {
          kind: 'table',
          caption: 'Differences between the two versions',
          head: ['Detail', 'Vietnamese resume', 'English resume'],
          rows: [
            [
              'Date format',
              'MM/YYYY: 03/2022 – Hiện tại',
              'Mon YYYY: Mar 2022 – Present',
            ],
            ['Numbers', '10.000 and 1,9 giây', '10,000 and 1.9 s'],
            [
              'Photo and birth year',
              'Depends on the employer, see below',
              'Leave both out',
            ],
            ['Zalo', 'You can list it if you use it', 'Leave it out'],
            ['Level for a new graduate', 'Fresher', 'Entry-level'],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            b('Dates.'),
            t(' Enter dates in the date fields of each entry, and never type '
              + 'them into the description. Set the date format of the '
              + 'resume to match its language: '),
            c('MM/YYYY'),
            t(' for Vietnamese and '),
            c('Mon YYYY'),
            t(' for English. For your current job, choose Present as the end '
              + 'date; the page prints '),
            c('Hiện tại'),
            t(' or '),
            c('Present'),
            t(' from the resume language. If you keep '),
            c('Mon YYYY'),
            t(' on a Vietnamese resume, the date prints as '),
            c('thg 3 2022'),
            t('. That is correct, but it is usually less common than '),
            c('03/2022'),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            b('Photo and birth year.'),
            t(' Leave both out for an English resume, a product company or a '
              + 'foreign employer. A local company, an SME, a bank or a '
              + 'state employer may still expect a plain headshot and a '
              + 'birth year, and a resume without them can read as '
              + 'incomplete there. Leave out gender, marital status, '
              + 'hometown and ID number (CCCD) in both versions. See also '),
            a(
              'Which sections a tech resume needs',
              '/guide/en/resume-sections',
            ),
            t('.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            b('Zalo.'),
            t(' In the Vietnamese version, you can add a contact line '
              + 'labelled Zalo if you use Zalo and want recruiters to '
              + 'message you there. Write '),
            c('cùng số'),
            t(' (same number) only when your Zalo number is the phone number '
              + 'shown on the resume. The English version should leave this '
              + 'line out, so the header holds only phone, email and '
              + 'professional links. This is a choice about presentation. It '
              + 'does not mean that readers of English resumes never use '
              + 'Zalo, or that everyone with a Vietnamese resume must list '
              + 'it.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The detailed rules for each kind of entry are in '),
            a(
              'Dates, education, languages and certificates',
              '/guide/en/entry-details',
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
  sources: [],
};

export default article;
