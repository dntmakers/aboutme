import { describe, expect, it } from 'vitest';

import { consentCopy } from '../../../app/i18n/consent';
import { editorProposalsCopy } from '../../../app/i18n/editor-proposals';
import { guideCopy } from '../../../app/i18n/guide';
import { guideView } from '../../../app/i18n/guide-review';
import { legalCopy } from '../../../app/i18n/legal';
import { legalView } from '../../../app/i18n/legal-review';
import { proposalClaimsCopy } from '../../../app/i18n/proposal-claims';
import { projectProposalsCopy }
  from '../../../app/i18n/project-proposals';

const text = (locale: 'vi' | 'en', reviewing: boolean, page: 'privacy'
  | 'terms') => JSON.stringify(legalView(locale, reviewing)[page]);

describe('review notices', () => {
  it.each(['vi', 'en'] as const)(
    'leaves every %s page as it is while the flag is off', (locale) => {
      expect(legalView(locale, false)).toBe(legalCopy[locale]);
      const view = guideView(locale, false);
      expect(view.canCannot).toEqual(guideCopy[locale].canCannot);
      expect(view.privacy).toEqual(guideCopy[locale].privacy);
      expect(view.troubleshooting)
        .toEqual(guideCopy[locale].troubleshooting);
      expect(view.tryRequest.after).toEqual(
        [{ kind: 'text', text: guideCopy[locale].tryRequest.after }]);
    });

  it.each([
    ['en', 'Review is on for every published resume', 'waiting proposals',
      'for up to 14 days', 'December 25, 2026'],
    ['vi', 'Mọi CV đang công khai đều được bật xem lại',
      'các đề xuất còn chờ', 'tối đa 14 ngày', '25/12/2026'],
  ] as const)('replaces the %s legal sentences', (
    locale, agents, exported, stored, updated,
  ) => {
    expect(text(locale, true, 'privacy')).toContain(agents);
    expect(text(locale, true, 'privacy')).toContain(exported);
    expect(text(locale, true, 'terms')).toContain(stored);
    const view = legalView(locale, true);
    expect(view.privacyUpdated).toContain(updated);
    expect(view.termsUpdated).toContain(updated);
  });

  it.each([
    ['vi', 'Mỗi đề xuất đang chờ còn giữ nguồn mà trợ lý nêu cho nội dung '
    + 'mới, gồm loại nguồn và một tên ngắn; dữ liệu này bị xóa cùng nội '
    + 'dung đề xuất.'],
    ['en', 'Each pending proposal also keeps the source the assistant named '
    + 'for new content, as a kind and a short name; it is deleted with the '
    + 'proposed text.'],
  ] as const)('tells %s readers which source is stored', (locale, sentence) => {
    expect(text(locale, true, 'privacy')).toContain(sentence);
    expect(text(locale, false, 'privacy')).not.toContain(sentence);
  });

  it.each([
    ['vi', 'cũng chờ bạn chấp nhận', 'sẽ chờ bạn chấp nhận'],
    ['en', 'also waits until you accept it', 'waits until you accept it'],
  ] as const)('says in %s that a library project change waits', (
    locale, consent, guide,
  ) => {
    expect(consentCopy[locale].projectsReview).toContain(consent);
    const item = guideView(locale, true).canCannot.can[5];
    expect(item).toEqual(expect.stringContaining(guide));
  });

  it.each(['vi', 'en'] as const)('rewrites the %s guide lists', (locale) => {
    const base = guideCopy[locale];
    const view = guideView(locale, true);
    expect(view.canCannot.can).toHaveLength(base.canCannot.can.length + 1);
    expect(view.canCannot.can.slice(7)).toEqual(base.canCannot.can.slice(6));
    expect(view.canCannot.cannot)
      .toHaveLength(base.canCannot.cannot.length + 1);
    expect(view.privacy.points)
      .toHaveLength(base.privacy.points.length + 1);
    expect(view.troubleshooting.pairs)
      .toHaveLength(base.troubleshooting.pairs.length + 1);
  });
});

const shape = (value: object) => Object.fromEntries(
  Object.entries(value).map(([key, item]) => [key, typeof item]));

describe('review catalogs', () => {
  it.each([
    ['editorProposals', editorProposalsCopy],
    ['projectProposals', projectProposalsCopy],
    ['proposalClaims', proposalClaimsCopy],
  ])('holds the same keys in both languages in %s', (_name, copy) => {
    expect(shape(copy.vi)).toEqual(shape(copy.en));
  });
});
