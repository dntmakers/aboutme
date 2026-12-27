import { mountSuspended } from '@nuxt/test-utils/runtime';
import { beforeEach, describe, expect, it } from 'vitest';

import { guideCopy } from '../../app/i18n/guide';
import { guideView } from '../../app/i18n/guide-review';
import GuidePage from '../../app/pages/guide/mcp.vue';
import { registerCapabilities } from '../support/capabilities';
import { setSiteLocale } from '../support/locale';

describe.each(['vi', 'en'] as const)('guide lists (%s)', (locale) => {
  const off = guideCopy[locale].canCannot;

  it('shows the catalog while change review is off', () => {
    const view = guideView(locale, false);
    expect(view.canCannot.can).toEqual(off.can);
    expect(view.canCannot.cannot).toEqual(off.cannot);
  });

  it('keeps the guide, skills and interview lines with review on', () => {
    const { can, cannot } = guideView(locale, true).canCannot;
    expect(can).toHaveLength(off.can.length + 1);
    expect(can.slice(-3)).toEqual(off.can.slice(-3));
    expect(cannot).toHaveLength(off.cannot.length + 1);
    expect(cannot.slice(0, -1)).toEqual(off.cannot);
  });
});

describe('guide page with change review on', () => {
  beforeEach(() => {
    setSiteLocale('en');
    clearNuxtData();
  });

  it('shows the review text', async () => {
    registerCapabilities({
      providerLogin: false, agentAccess: true, changeReview: true,
    });
    const wrapper = await mountSuspended(GuidePage);
    const count = (selector: string) => wrapper.findAll(selector).length;
    expect(count('[data-testid="guide-can"] li')).toBe(10);
    expect(count('[data-testid="guide-cannot"] li')).toBe(7);
    expect(count('[data-testid="guide-privacy"] li')).toBe(6);
    expect(count('[data-testid="guide-troubleshooting"] dt')).toBe(7);
    wrapper.unmount();
  });
});
