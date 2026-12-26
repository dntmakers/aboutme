import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it } from 'vitest';

import WrittenReviewRow
  from '../../app/components/shared-review/WrittenReviewRow.vue';
import { sharedReviewCopy } from '../../app/i18n/shared-review';
import { setSiteLocale } from '../support/locale';
import { comment, summary, written } from './support';

describe.each(['en', 'vi'] as const)('a written review (%s)', (locale) => {
  const copy = sharedReviewCopy[locale];
  beforeEach(() => setSiteLocale(locale));

  it('links to the form only while the resume accepts it', async () => {
    const open = await mountSuspended(WrittenReviewRow, {
      props: {
        item: summary('review-1'),
        detail: undefined,
        expanded: false,
        locale,
      },
    });
    expect(open.get('[data-written-link]').attributes('href'))
      .toBe('/app/review/sample-person');
    const closed = await mountSuspended(WrittenReviewRow, {
      props: {
        item: summary('review-2', false),
        detail: undefined,
        expanded: false,
        locale,
      },
    });
    expect(closed.find('[data-written-link]').exists()).toBe(false);
    expect(open.get('[data-written-link]').classes())
      .toEqual(expect.arrayContaining(['text-link', 'underline']));
    expect(closed.get('[data-closed]').text()).toBe(copy.closed);
  });

  it('counts the comments apart from the button that opens them', async () => {
    const wrapper = await mountSuspended(WrittenReviewRow, {
      props: {
        item: summary('review-1'),
        detail: undefined,
        expanded: false,
        locale,
      },
    });
    const toggle = wrapper.get('[data-action="written-toggle"]');
    expect(toggle.text())
      .toBe(locale === 'vi' ? 'Nhận xét của bạn' : 'Your comments');
    expect(toggle.attributes('aria-expanded')).toBe('false');
    expect(toggle.classes()).toContain('font-semibold');
    expect(wrapper.get('[data-written-detail]').text())
      .toMatch(locale === 'vi' ? /^1 nhận xét, 0 / : /^1 comment, 0 /);
  });

  it('shows review text as text', async () => {
    const wrapper = await mountSuspended(WrittenReviewRow, {
      props: {
        item: summary('review-1'),
        detail: {
          kind: 'ready',
          review: written([comment('o1', '<img src=x onerror=alert(1)>')]),
        },
        expanded: true,
        locale,
      },
    });
    expect(wrapper.find('img').exists()).toBe(false);
    expect(wrapper.get('[data-review-text]').text())
      .toBe('<img src=x onerror=alert(1)>');
    expect(wrapper.text()).toContain(copy.overallLabel);
  });

  it('offers Edit while open and names the resume in each action', async () => {
    const mount = (isOpen: boolean) => mountSuspended(WrittenReviewRow, {
      props: {
        item: summary('review-1', isOpen),
        detail: undefined,
        expanded: false,
        locale,
      },
    });
    const wrapper = await mount(true);
    const edit = wrapper.get('[data-action="written-edit"]');
    expect(edit.text()).toBe(copy.edit);
    expect(edit.attributes('href')).toBe('/app/review/sample-person');
    for (const name of ['written-edit', 'written-delete', 'written-toggle']) {
      const button = wrapper.get(`[data-action="${name}"]`);
      expect(button.attributes('aria-label')).toContain(button.text());
      expect(button.attributes('aria-label'))
        .toContain('aboutme.vn/sample-person');
      expect(button.classes().join(' ')).toMatch(/pointer-coarse:min-h-11/);
    }
    expect((await mount(false)).find('[data-action="written-edit"]').exists())
      .toBe(false);
  });
});
