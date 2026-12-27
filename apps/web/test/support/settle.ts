import { flushPromises } from '@vue/test-utils';

export async function settle(): Promise<void> {
  for (let turn = 0; turn < 5; turn += 1) {
    await flushPromises();
    await new Promise((resolve) => {
      setTimeout(resolve, 10);
    });
  }
}
