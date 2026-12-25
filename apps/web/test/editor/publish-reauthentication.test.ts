import { mount } from '@vue/test-utils';
import { nextTick } from 'vue';
import { afterEach, describe, expect, it } from 'vitest';

import PublishReauthentication
  from '../../app/components/editor/PublishReauthentication.vue';
import { publishCopy } from '../../app/i18n/publish';

const mounted: { unmount: () => void }[] = [];

function show(props: Record<string, unknown> = {}) {
  const wrapper = mount(PublishReauthentication, {
    attachTo: document.body,
    props: {
      state: { kind: 'idle' },
      copy: publishCopy.en,
      busy: false,
      passwordReauth: false,
      password: '',
      providerLinkActivated: false,
      ...props,
    } as never,
  });
  mounted.push(wrapper);
  return wrapper;
}

const focused = () =>
  document.activeElement?.getAttribute('data-action') ?? null;

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('PublishReauthentication', () => {
  it('sends the password on Enter once it is typed', async () => {
    const wrapper = show({
      state: { kind: 'reauth-required', method: 'password' },
      passwordReauth: true,
    });
    const password = wrapper.get('[data-action="publish-password"]');
    await password.trigger('keydown', { key: 'Enter' });
    expect(wrapper.emitted('submit-password')).toBeUndefined();
    await wrapper.setProps({ password: 'secret' });
    await password.trigger('keydown', { key: 'Enter' });
    expect(wrapper.emitted('submit-password')).toHaveLength(1);
    await wrapper.setProps({ busy: true });
    await password.trigger('keydown', { key: 'Enter' });
    expect(wrapper.emitted('submit-password')).toHaveLength(1);
  });

  it('moves to the password when it is asked, and after a wrong one',
    async () => {
      const wrapper = show();
      const asked = {
        state: { kind: 'reauth-required', method: 'password' },
        passwordReauth: true,
        busy: false,
      };
      await wrapper.setProps(asked as never);
      await nextTick();
      expect(focused()).toBe('publish-password');
      (document.activeElement as HTMLElement).blur();
      await wrapper.setProps({ busy: true } as never);
      await wrapper.setProps({
        ...asked, state: { kind: 'reauth-wrong-password', method: 'password' },
      } as never);
      await nextTick();
      expect(focused()).toBe('publish-password');
    });

  it.each([
    [{ kind: 'reauth-required', method: 'provider' },
      'publish-provider-start'],
    [{ kind: 'provider-started', authorizeUrl: 'https://example.com/' },
      'publish-provider-link'],
    [{ kind: 'reauth-second-factor' }, 'publish-second-factor-link'],
  ])('moves to the step of %o', async (state, action) => {
    const wrapper = show();
    await wrapper.setProps({ state } as never);
    await nextTick();
    expect(focused()).toBe(action);
  });
});
