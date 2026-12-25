import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { readFileSync } from 'node:fs';
import { defineComponent, h } from 'vue';

import { useCapabilities } from '../app/composables/useCapabilities';
import { useReviewCapability } from '../app/composables/useReviewCapability';
import { registerCapabilities } from './support/capabilities';

const Probe = defineComponent({
  async setup() {
    const notice = await useReviewCapability();
    const { changeReview } = useCapabilities();
    return () => h('div', {
      'data-notice': String(notice.value),
      'data-client': String(changeReview.value),
    });
  },
});

async function probe(): Promise<[string?, string?]> {
  const wrapper = await mountSuspended(Probe);
  await flushPromises();
  const el = wrapper.get('div');
  return [el.attributes('data-notice'), el.attributes('data-client')];
}

const review = (changeReview: boolean) => registerCapabilities({
  providerLogin: false, agentAccess: true, changeReview,
});

describe('review capability', () => {
  beforeEach(() => {
    clearNuxtData();
  });

  it('is on when the server says so', async () => {
    review(true);
    expect(await probe()).toEqual(['true', 'true']);
  });

  it('is off when the read fails', async () => {
    registerCapabilities(null);
    expect(await probe()).toEqual(['false', 'false']);
  });
});

describe('review capability after a server render', () => {
  const warn = vi.spyOn(console, 'warn');

  async function hydrate(rendered: boolean) {
    const app = useNuxtApp();
    app.payload.data['review-capability'] = rendered;
    app.isHydrating = true;
    warn.mockClear();
    warn.mockImplementation(() => {});
    const seen = probe();
    await flushPromises();
    app.isHydrating = false;
    const [notice] = await seen;
    await vi.waitFor(() => expect(notice).toBe(String(rendered)));
    return notice;
  }

  const warned = () => warn.mock.calls
    .filter(([text]) => text === 'review-capability-mismatch');

  beforeEach(() => {
    clearNuxtData();
  });
  afterEach(() => {
    useNuxtApp().isHydrating = false;
    warn.mockReset();
  });

  it.each([true, false])('keeps the %s text on a mismatch and says so once',
    async (rendered) => {
      review(!rendered);
      expect(await hydrate(rendered)).toBe(String(rendered));
      await vi.waitFor(() => expect(warned())
        .toEqual([['review-capability-mismatch']]));
    });

  it('says nothing when both agree or the read fails', async () => {
    review(true);
    expect(await hydrate(true)).toBe('true');
    await flushPromises();
    expect(warned()).toEqual([]);
    clearNuxtData();
    registerCapabilities(null);
    expect(await hydrate(true)).toBe('true');
    await flushPromises();
    expect(warned()).toEqual([]);
  });

  it('reads the server\'s own flag at run time', () => {
    const config = readFileSync('nuxt.config.ts', 'utf8');
    expect(config).toContain(
      'changeReview: \'{{CHANGE_REVIEW_ENABLED}}\'');
    expect(config).toContain('experimental: { envExpansion: true }');
  });
});
