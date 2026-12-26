import { mountSuspended } from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { ref } from 'vue';
import { afterEach, expect, it, vi } from 'vitest';

import TrackAddToProjectDialog from
  '../../app/components/tracks/TrackAddToProjectDialog.vue';
import { tracksCopy } from '../../app/i18n/tracks';
import { project } from '../projects/fixtures';
import { setSiteLocale } from '../support/locale';
import { entry } from './fixtures';

const copy = tracksCopy.en;
const mounted: { unmount: () => void }[] = [];

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

it.each([true, false])(
  'shows one ended-session notice with one retry while reading is %s',
  async (loading) => {
    setSiteLocale('en');
    const controller = {
      library: ref([project({ linkedResumeIds: ['resume-1'] })]),
      loaded: ref(true),
      loadFailed: ref(false),
      resumes: ref(null),
      resumesLoading: ref(loading),
      busy: ref(false),
      addNotice: ref<string | null>(null),
      loadResumes: vi.fn(),
    };
    mounted.push(await mountSuspended(TrackAddToProjectDialog, {
      attachTo: document.body,
      props: {
        entry: entry({ body: 'Text', projectId: project().id }),
        controller: controller as never,
        copy,
        locale: 'en',
      },
    }));
    document.body.querySelector<HTMLElement>('#track-add-text')!.click();
    await flushPromises();
    const dialog = document.body.querySelector('[role="dialog"]')!;
    const other = loading ? copy.resumesChecking : copy.resumesFailed;
    expect(dialog.textContent).toContain(other);

    controller.addNotice.value = 'session-lost';
    await flushPromises();
    expect(dialog.textContent).toContain(copy.sessionLost);
    expect(dialog.textContent).not.toContain(other);
    expect(dialog.querySelectorAll('[role="alert"]')).toHaveLength(1);
    const retry = dialog.querySelectorAll<HTMLButtonElement>(
      '[data-action="track-add-session-retry"], '
      + '[data-action="track-add-resumes-retry"]');
    expect(retry).toHaveLength(1);
    expect(retry[0]!.disabled).toBe(loading);

    controller.resumesLoading.value = false;
    await flushPromises();
    retry[0]!.click();
    expect(controller.loadResumes).toHaveBeenCalledOnce();
  });
