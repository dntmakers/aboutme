import { beforeEach, describe, expect, it } from 'vitest';
import { mountSuspended, registerEndpoint } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { setResponseStatus } from 'h3';
import ViewsIndexPage from '../../app/pages/app/views/index.vue';
import { setSiteLocale } from '../support/locale';

const summary = {
  today: '2026-09-26',
  resumes: [
    {
      id: 'resume-1',
      title: 'Backend engineer',
      slug: 'ada-lovelace',
      live: true,
      last7: { real: 4, filtered: 9 },
      last30: { real: 12, filtered: 31 },
      last90: { real: 20, filtered: 12345 },
    },
  ],
};

const draftSummary = {
  today: '2026-09-26',
  resumes: [
    {
      id: 'resume-2',
      title: 'Designer',
      slug: null,
      live: false,
      last7: { real: 0, filtered: 0 },
      last30: { real: 0, filtered: 0 },
      last90: { real: 0, filtered: 0 },
    },
  ],
};

describe('views index page', () => {
  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
  });

  it('lists a resume with its 7/30/90-day totals, linking to its page',
    async () => {
      registerEndpoint('/api/v1/views', () => ({ data: summary }));
      const wrapper = await mountSuspended(ViewsIndexPage);
      await flushPromises();

      const row = wrapper.get('[data-testid="views-resume-resume-1"]');
      expect(row.text()).toContain('Backend engineer');
      expect(row.text()).toContain('aboutme.vn/ada-lovelace');
      expect(row.findAll('dd').map((cell) =>
        cell.findAll('span').map((line) => line.text()))).toEqual([
        ['4 real views', '9 not counted'],
        ['12 real views', '31 not counted'],
        ['20 real views', '12,345 not counted'],
      ]);
      expect(wrapper.get('[data-testid="views-lead"]').text()).toBe(
        'Only you see these numbers. Visits that look automated, such as '
        + 'search engines, are not counted as real views.');
      expect(row.get('a').attributes('href')).toBe('/app/views/resume-1');
      const markRow = row.get('[data-state-mark]').element.parentElement;
      expect(markRow?.classList.contains('pt-8')).toBe(true);
    });

  it('marks an unpublished resume as a draft, with no public link',
    async () => {
      registerEndpoint('/api/v1/views', () => ({ data: draftSummary }));
      const wrapper = await mountSuspended(ViewsIndexPage);
      await flushPromises();

      const row = wrapper.get('[data-testid="views-resume-resume-2"]');
      expect(row.text()).toContain('Draft');
      expect(row.find('[data-public-link]').exists()).toBe(false);
    });

  it('shows an empty state when no resume has stored counts', async () => {
    registerEndpoint('/api/v1/views', () => (
      { data: { today: '2026-09-26', resumes: [] } }
    ));
    const wrapper = await mountSuspended(ViewsIndexPage);
    await flushPromises();

    expect(wrapper.get('[data-testid="views-empty"]').text()).toContain(
      'No resume has been published yet',
    );
  });

  it('shows an error state when the list fails to load', async () => {
    registerEndpoint('/api/v1/views', (event) => {
      setResponseStatus(event, 500);
      return { error: { code: 'internal_error', message: 'failed' } };
    });
    const wrapper = await mountSuspended(ViewsIndexPage);
    await flushPromises();

    expect(wrapper.get('[data-testid="views-unavailable"]').text()).toContain(
      'Could not load views',
    );
  });

  it('speaks Vietnamese by default', async () => {
    setSiteLocale('vi');
    registerEndpoint('/api/v1/views', () => ({ data: summary }));
    const wrapper = await mountSuspended(ViewsIndexPage);
    await flushPromises();

    expect(wrapper.text()).toContain('Lượt xem');
    expect(wrapper.get('[data-testid="views-lead"]').text()).toBe(
      'Chỉ bạn thấy số liệu này. Lượt truy cập có vẻ do máy tự động, như công '
      + 'cụ tìm kiếm, không được tính là lượt xem thật.');
    expect(wrapper.findAll('dd span').map((line) => line.text())).toEqual([
      '4 lượt xem thật', '9 lượt không tính',
      '12 lượt xem thật', '31 lượt không tính',
      '20 lượt xem thật', '12.345 lượt không tính',
    ]);
  });
});
