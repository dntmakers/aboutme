import {
  a,
  b,
  c,
  type KnowledgeArticle,
  t,
} from '../../../app/knowledge/types';

const article: KnowledgeArticle = {
  lead: [t('A sample lead with '), b('strong'), t(' text.')],
  sections: [
    {
      id: 'first-part',
      heading: 'First part',
      blocks: [
        { kind: 'paragraph', runs: [t('Run '), c('git log'), t('.')] },
        {
          kind: 'list',
          ordered: true,
          items: [[t('One')], [a('Templates', '/templates')]],
        },
      ],
    },
    {
      id: 'second-part',
      heading: 'Second part',
      blocks: [
        {
          kind: 'example',
          verdict: 'good',
          text: 'Built a queue worker in Go.',
          note: [t('It names a scope.')],
        },
        { kind: 'example', verdict: 'avoid', text: 'Did tasks.' },
      ],
    },
    {
      id: 'third-part',
      heading: 'Third part',
      blocks: [
        {
          kind: 'table',
          caption: 'Headings',
          head: ['Vietnamese', 'English'],
          rows: [['Kỹ năng', 'Skills']],
        },
        { kind: 'note', runs: [t('Keep it short.')] },
      ],
    },
  ],
  actions: [
    { label: 'Create a resume', to: '/templates' },
    { label: 'See templates', to: '/templates?role=fresher' },
  ],
  sources: [{ label: 'Example source', href: 'https://example.com/source' }],
};

export default article;
