import { mountSuspended } from '@nuxt/test-utils/runtime';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import TrackFilters from '../../app/components/tracks/TrackFilters.vue';
import type { TrackFilterValues }
  from '../../app/components/tracks/trackQuery';
import { tracksCopy } from '../../app/i18n/tracks';

const SEARCH = '[data-testid="tracks-search"]';

async function mountFilters(filters: TrackFilterValues = {}) {
  const wrapper = await mountSuspended(TrackFilters, {
    props: {
      filters, technologies: ['Go'], projects: [], copy: tracksCopy.en,
      locale: 'en',
    },
  });
  vi.useFakeTimers();
  const input = wrapper.get(SEARCH);
  return {
    wrapper,
    input,
    text: () => (input.element as HTMLInputElement).value,
    sent: () => (wrapper.emitted('change') ?? []).map(([value]) => value),
  };
}

describe('tracks search', () => {
  beforeEach(() => vi.useRealTimers());
  afterEach(() => vi.useRealTimers());

  it('keeps the words typed while the address catches up', async () => {
    const { wrapper, input, text, sent } = await mountFilters();
    await input.setValue('Học ');
    vi.advanceTimersByTime(300);
    expect(sent()).toEqual([{ q: 'Học' }]);

    await input.setValue('Học P');
    await wrapper.setProps({ filters: { q: 'Học' } });

    expect(text()).toBe('Học P');
    vi.advanceTimersByTime(300);
    expect(sent().at(-1)).toEqual({ q: 'Học P' });
  });

  it('keeps a late address from undoing a finished word', async () => {
    const { wrapper, input, text } = await mountFilters();
    await input.setValue('Go');
    vi.advanceTimersByTime(300);
    await input.setValue('Go x');
    vi.advanceTimersByTime(300);

    await wrapper.setProps({ filters: { q: 'Go x' } });

    expect(text()).toBe('Go x');
  });

  it('waits for a composed word before it searches', async () => {
    const { wrapper, input, sent } = await mountFilters();
    await input.setValue('Ho');
    await input.trigger('compositionstart');
    vi.advanceTimersByTime(1000);
    expect(sent()).toEqual([]);
    await wrapper.setProps({ filters: { q: 'elsewhere' } });

    (input.element as HTMLInputElement).value = 'Học';
    await input.trigger('compositionend');
    await wrapper.vm.$nextTick();
    vi.advanceTimersByTime(300);

    expect(sent().at(-1)).toEqual({ q: 'Học' });
  });

  it('searches after a composition that changed nothing', async () => {
    const { input, sent } = await mountFilters();
    await input.setValue('Ho');
    await input.trigger('compositionstart');
    await input.trigger('compositionend');
    vi.advanceTimersByTime(300);

    expect(sent()).toEqual([{ q: 'Ho' }]);
  });

  it('sends the typed text with another filter, once', async () => {
    const { wrapper, input, sent } = await mountFilters({ q: 'old' });
    await input.setValue('new');

    await wrapper.get('input[type="radio"][value="work"]').setValue(true);
    vi.advanceTimersByTime(1000);

    expect(sent()).toEqual([{ q: 'new', kind: 'work' }]);
  });

  it('follows an address changed from outside', async () => {
    const { wrapper, text } = await mountFilters({ q: 'old' });

    await wrapper.setProps({ filters: {} });

    expect(text()).toBe('');
  });

  it('forgets a pending search when it is cleared', async () => {
    const { wrapper, input, text, sent } = await mountFilters();
    await input.setValue('typo');

    (wrapper.vm as unknown as { clearSearch: () => void }).clearSearch();
    await wrapper.vm.$nextTick();
    vi.advanceTimersByTime(1000);

    expect(text()).toBe('');
    expect(sent()).toEqual([]);
  });
});

describe('filters below 1024 px', () => {
  it('returns to Filters when Clear all removes the chips', async () => {
    const wrapper = await mountSuspended(TrackFilters, {
      attachTo: document.body,
      props: {
        filters: { kind: 'work' }, technologies: ['Go'], projects: [],
        copy: tracksCopy.en, locale: 'en',
      },
    });
    const clear = wrapper.get('[data-action="tracks-filters-clear-all"]');
    (clear.element as HTMLElement).focus();
    await clear.trigger('click');
    await wrapper.setProps({ filters: {} });
    await wrapper.vm.$nextTick();

    expect(document.activeElement?.getAttribute('data-action'))
      .toBe('tracks-filters-open');
    wrapper.unmount();
  });

  it('labels the kind control in the sheet', async () => {
    const wrapper = await mountSuspended(TrackFilters, {
      attachTo: document.body,
      props: {
        filters: {}, technologies: ['Go'], projects: [],
        copy: tracksCopy.en, locale: 'en',
      },
    });
    await wrapper.get('[data-action="tracks-filters-open"]').trigger('click');
    await vi.waitFor(() => expect(document.body.querySelector(
      '[data-testid="tracks-filter-sheet"]')).not.toBeNull());
    const sheet = document.body.querySelector(
      '[data-testid="tracks-filter-sheet"]')!;

    expect([...sheet.querySelectorAll('[data-field-label], label[for]')]
      .map((label) => label.textContent?.trim()))
      .toEqual(['Kind', 'Technology', 'Project']);
    wrapper.unmount();
  });
});
