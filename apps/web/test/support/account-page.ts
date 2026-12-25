import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { defineComponent, h } from 'vue';
import { browser } from './account';

const mounted: { unmount: () => void }[] = [];

export async function inAccountPage<T>(
  setup: (auth: ReturnType<typeof useAuth>) => T,
) {
  let made!: { auth: ReturnType<typeof useAuth>; value: T };
  const wrapper = await mountSuspended(defineComponent({
    setup() {
      const auth = useAuth();
      made = { auth, value: setup(auth) };
      return () => h('div');
    },
  }));
  mounted.push(wrapper);
  await made.auth.refresh();
  await flushPromises();
  return made;
}

export function leaveAccountPages(): void {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
}

export async function switchTo(
  auth: ReturnType<typeof useAuth>,
  account: string,
): Promise<void> {
  browser.account = account;
  await auth.refresh();
  await flushPromises();
}
