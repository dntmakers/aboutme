import { beforeEach, describe, expect, it } from 'vitest';
import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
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

describe('review capability', () => {
  beforeEach(() => {
    clearNuxtData();
  });

  it('is on when the server says so', async () => {
    registerCapabilities({
      providerLogin: false, agentAccess: true, changeReview: true,
    });
    expect(await probe()).toEqual(['true', 'true']);
  });

  it('is off when the read fails', async () => {
    registerCapabilities(null);
    expect(await probe()).toEqual(['false', 'false']);
  });
});
