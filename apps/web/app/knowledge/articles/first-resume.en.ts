import { a, b, c, type KnowledgeArticle, t } from '../types';

const article: KnowledgeArticle = {
  lead: [
    t('Having no job yet does not mean an empty page. Projects, a '
      + 'graduation project, an internship and awards all belong on a '
      + 'resume, as long as you say clearly what you did and what came of '
      + 'it. This guide goes through a new graduate\'s resume from top to '
      + 'bottom, one section at a time.'),
  ],
  sections: [
    {
      id: 'instead-of-experience',
      heading: 'What stands in for experience',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('A first resume does not need years of work. It needs things '
              + 'you built or did yourself, which a reader can ask you about '
              + 'in an interview.'),
          ],
        },
        {
          kind: 'table',
          caption: 'What you already have and where it goes',
          head: ['You have', 'Put it under', 'Make clear'],
          rows: [
            [
              'Personal projects, course projects, open source contributions',
              'Projects',
              'Scope, technology, result, link',
            ],
            [
              'Graduation project',
              'Education, as one bullet; move it to Projects once it has a '
              + 'repository link',
              'Topic, your part, the score if you have one',
            ],
            [
              'Internship',
              'Experience',
              'What you produced during the internship, not only the '
              + 'company name',
            ],
            [
              'Awards, scholarships',
              'Education, as one or two bullets',
              'The rank and the scope of the contest',
            ],
            [
              'Clubs, volunteering, talks',
              'Activities',
              'The activity and what you did',
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('If you have nothing from this table yet, do not make '
              + 'something up. Finish one small project and write about it: '
              + 'a project you really built is worth more than a line nobody '
              + 'can check.'),
          ],
        },
      ],
    },
    {
      id: 'objective',
      heading: 'An objective in two lines',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('The '),
            b('Objective'),
            t(' section is for new graduates and interns only; people with '
              + 'work history use a Summary instead. Two lines are enough. '
              + 'They answer three questions: which role you are applying '
              + 'for, which stack you use, and what work you want to do.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Entry-level Java developer with two web projects built on '
            + 'Spring Boot and PostgreSQL during university. Looking for a '
            + 'backend role on a product team, starting with REST APIs and '
            + 'unit tests.',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text:
            'I am a fresh graduate who is passionate about technology, '
            + 'eager to learn, and hoping to work in a dynamic environment.',
          note: [
            t('It uses “I”, names no role, and gives the reader nothing to '
              + 'check.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The headline under your name works the same way: the title '
              + 'and three or four core skills, such as '),
            c('Entry-level Java Developer · Spring Boot'),
            t('. A Vietnamese resume says '),
            c('Fresher'),
            t(' where an English one says '),
            c('Entry-level'),
            t('. Do not turn it into '),
            c('Junior'),
            t(': a different level is a different claim about you.'),
          ],
        },
      ],
    },
    {
      id: 'education',
      heading: 'Education first',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('Before your first job, Education is the section where you '
              + 'have the most to say. Put it right after the Objective, and '
              + 'Projects after it.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('The degree and the school are separate fields. Write the '
                + 'degree type, then the major: '),
              c('Bachelor of Engineering in Information Technology'),
              t(', '),
              c('Bachelor of Science in Computer Science'),
              t('.'),
            ],
            [
              t('Always give the GPA with its scale: '),
              c('GPA 3.4/4'),
              t(' or '),
              c('GPA 8.2/10'),
              t('. List it when your university classifies your result as '
                + 'Khá or better. In an English resume, give the number and '
                + 'do not translate the rank.'),
            ],
            [
              t('The GPA does not stay forever. After about two years of '
                + 'work, drop it when you apply to a product company or a '
                + 'foreign employer. Keep it for a bank or a state employer, '
                + 'which often still asks for it.'),
            ],
            [
              t('Keep one or two awards as bullets beside the GPA, with '
                + 'the rank and the scope: '),
              c('Second prize, university student programming contest'),
              t('. A scholarship you received in several semesters counts '
                + 'as one award; state the number of semesters. A project is '
                + 'not an award.'),
            ],
            [
              t('A graduation project with no link can be one bullet here, '
                + 'with its score if you have one: '),
              c('Graduation project (9.2/10): ...'),
              t('.'),
            ],
            [
              t('A coding bootcamp is its own Education entry: the program '
                + 'name in the degree field and the provider in the school '
                + 'field.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A separate Awards section is worth adding only when you '
              + 'have three or more different awards, or one whose name '
              + 'matters for the role, such as a national programming '
              + 'Olympiad prize or an ICPC regional rank. Once an award is '
              + 'in its own section, do not repeat it under Education.'),
          ],
        },
      ],
    },
    {
      id: 'projects',
      heading: 'Projects carry the page',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('For a new graduate, Projects does the job that Experience '
              + 'does later. Each project needs three things: the scope '
              + '(what system, and which part was yours), the technology, '
              + 'and the result. Start each bullet with a verb, and do not '
              + 'use “I” as the subject.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Built a badminton court booking REST API with Spring Boot and '
            + 'PostgreSQL in a team of 4: 14 endpoints, with unit tests for '
            + 'booking and cancelling.',
        },
        {
          kind: 'example',
          verdict: 'good',
          text:
            'Tuned the court list query, cutting response time from 900 ms '
            + 'to 150 ms in a test with 10,000 bookings.',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Took part in developing the project.',
          note: [
            t('It names no system, no part that was yours, and no result.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Used Java, Spring, MySQL, Redis, Kafka, AWS.',
          note: [
            t('This is a skills list in the wrong place, not something you '
              + 'did.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('Give a number only when it is true and you can explain it '
              + 'in an interview. With nothing measured yet, describe the '
              + 'scope: how many screens, how many endpoints, how many '
              + 'people on the team. Never invent a number.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A project with a repository link goes under Projects and is '
              + 'not repeated under Education. '),
            a('Turn projects into proof', '/guide/en/projects-as-proof'),
            t(' explains how to write a project a reader can check, and '
              + 'how to attach evidence from GitHub.'),
          ],
        },
      ],
    },
    {
      id: 'skills',
      heading: 'Skills you can defend',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('List only what you are ready to answer detailed questions '
              + 'about. For a new graduate, one main stack plus Git and SQL '
              + 'is enough. Keep six to ten names in total, each written as '
              + 'its own project writes it: '),
            c('Node.js'),
            t(', not '),
            c('NodeJS'),
            t('; '),
            c('PostgreSQL'),
            t(', not '),
            c('Postgre'),
            t('; '),
            c('JavaScript'),
            t(', not '),
            c('Javascript'),
            t('.'),
          ],
        },
        {
          kind: 'example',
          verdict: 'good',
          text: 'Java, Spring Boot, PostgreSQL, Git, Docker, REST API',
        },
        {
          kind: 'example',
          verdict: 'avoid',
          text: 'Backend (Go/Java/Node...), All kinds of databases, Teamwork',
          note: [
            t('Several things share one line, so no name is left to search '
              + 'for; a soft skill does not belong in the technical list.'),
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('If your template shows skill levels, set them from 1 (used '
              + 'in one project) to 5 (daily use, could mentor others), or '
              + 'leave the level empty rather than guess. Repeat the main '
              + 'names inside your project bullets, where they show real '
              + 'use. '),
            a('What an ATS reads in your resume', '/guide/en/ats-basics'),
            t(' explains why.'),
          ],
        },
      ],
    },
    {
      id: 'certificates',
      heading: 'Certificates that fill a gap, and when to drop them',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('With no work history, an online certificate that matches '
              + 'your target stack fills that gap. A course completion '
              + 'usually carries less weight than a proctored exam, so list '
              + 'only the ones that cover something your resume lacks, not '
              + 'every course you took.'),
          ],
        },
        {
          kind: 'list',
          ordered: false,
          items: [
            [
              t('Write the official English title of the certificate, even '
                + 'in a Vietnamese resume, for example '),
              c('ISTQB Certified Tester Foundation Level'),
              t('.'),
            ],
            [t('Give the issuer and the month you received it.')],
            [
              t('Once a job or a stronger project takes its place, remove '
                + 'the online certificate.'),
            ],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('A language score belongs under Languages, with the test and '
              + 'the score in the entry name, for example '),
            c('English (TOEIC 750)'),
            t('. '),
            a(
              'Dates, education, languages and certificates',
              '/guide/en/entry-details',
            ),
            t(' has the details.'),
          ],
        },
      ],
    },
    {
      id: 'checklist',
      heading: 'One page, checked',
      blocks: [
        {
          kind: 'paragraph',
          runs: [
            t('A first resume should fit on one A4 page. Before you send '
              + 'it, read it once more against this list:'),
          ],
        },
        {
          kind: 'list',
          ordered: true,
          items: [
            [
              t('The whole resume is in one language, the language of the '
                + 'job post. See '),
              a(
                'Vietnamese or English: choosing your resume language',
                '/guide/en/resume-language',
              ),
              t('.'),
            ],
            [
              t('Section headings are the common ones: Objective, '
                + 'Education, Projects, Skills, Certifications, Languages, '
                + 'Activities.'),
            ],
            [
              t('Every project has a scope, a technology and a result. No '
                + 'line like “Took part in developing the project” is left.'),
            ],
            [t('Every number is true, and you can explain it.')],
            [
              t('The GPA has its scale. Dates are in the date fields, not '
                + 'typed into a description; an English resume shows them as '),
              c('Mon YYYY'),
              t(', for example '),
              c('Jun 2026'),
              t('.'),
            ],
            [t('Skills are six to ten names, spelled correctly.')],
            [
              t('Contact details hold your email, phone, and district or '
                + 'city. Add a GitHub link only when the repositories pinned '
                + 'there show real work. Leave out gender, marital status, '
                + 'hometown and ID number, and leave out Facebook.'),
            ],
            [t('Vietnamese text keeps its full diacritics.')],
          ],
        },
        {
          kind: 'paragraph',
          runs: [
            t('The Fresher/Intern template on the '),
            a('Library', '/templates?role=fresher'),
            t(' page shows a scholarship, a graduation project and a prize '
              + 'written as bullets under Education.'),
          ],
        },
      ],
    },
  ],
  actions: [
    { label: 'Start from a fresher template', to: '/templates?role=fresher' },
  ],
  sources: [],
};

export default article;
