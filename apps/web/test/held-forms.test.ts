import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import {
  mockNuxtImport,
  mountSuspended,
  registerEndpoint,
} from '@nuxt/test-utils/runtime';
import { flushPromises } from '@vue/test-utils';
import { ref } from 'vue';
import CreateResumeDialog from
  '../app/components/editor/list/CreateResumeDialog.vue';
import RenameResumeDialog from
  '../app/components/editor/list/RenameResumeDialog.vue';
import ProjectCreateDialog from
  '../app/components/projects/ProjectCreateDialog.vue';
import ProjectLanguageDialog from
  '../app/components/projects/ProjectLanguageDialog.vue';
import ProjectReleaseDialog from
  '../app/components/projects/ProjectReleaseDialog.vue';
import {
  holdsUnsavedWork,
} from '../app/composables/useUnsavedNavigationGuard';
import { projectsCopy } from '../app/i18n/projects';
import NewResumePage from '../app/pages/app/new.vue';
import { project, resumeSummary } from './projects/fixtures';
import { setSiteLocale } from './support/locale';

mockNuxtImport('navigateTo', () => vi.fn());
vi.mock('../app/composables/useResumeList', async (importOriginal) => ({
  ...await importOriginal<
    typeof import('../app/composables/useResumeList')>(),
  useResumeList: () => ({
    view: ref({ kind: 'ready', items: [] }),
    create: vi.fn(),
  }),
}));
registerEndpoint('/api/v1/me', () => ({
  data: {
    user: {
      id: 'ada', email: 'ada@example.com', name: null, avatarKey: null,
      hasPassword: true,
    },
    csrfToken: 'csrf',
    identities: [],
  },
}));

const mounted: { unmount: () => void }[] = [];

async function mount(
  component: Parameters<typeof mountSuspended>[0],
  options: Parameters<typeof mountSuspended>[1],
) {
  const wrapper = await mountSuspended(component, {
    attachTo: document.body,
    ...options,
  });
  mounted.push(wrapper);
  await flushPromises();
  return wrapper;
}

async function type(selector: string, value: string): Promise<void> {
  const input = document.body.querySelector<HTMLInputElement>(selector)!;
  input.value = value;
  input.dispatchEvent(new Event('input', { bubbles: true }));
  await flushPromises();
}

beforeEach(() => {
  setSiteLocale('en');
  clearNuxtData();
});

afterEach(() => {
  for (const wrapper of mounted.splice(0)) wrapper.unmount();
});

describe('typed text in a create form is held work', () => {
  it('in the new resume dialog', async () => {
    await mount(CreateResumeDialog, {
      props: { open: true, busy: false, retained: null },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('input[name="title"]', 'My CV');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('in the rename dialog', async () => {
    await mount(RenameResumeDialog, {
      props: { item: resumeSummary('resume-1'), busy: false },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('input[name="title"]', 'Renamed');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('in the new project dialog', async () => {
    await mount(ProjectCreateDialog, {
      props: {
        open: true, state: 'idle', copy: projectsCopy.en, resumes: [],
      },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('#project-create-name', 'Shop site');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('in the project language dialog', async () => {
    await mount(ProjectLanguageDialog, {
      props: { open: true, existing: ['vi', 'en'], copy: projectsCopy.en },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('input', 'fr');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('in the change address dialog', async () => {
    await mount(ProjectReleaseDialog, {
      props: {
        open: true,
        kind: 'address',
        project: project(),
        copy: projectsCopy.en,
        action: {
          state: { value: { kind: 'idle' } },
          reset: () => {},
        } as never,
      },
    });
    expect(holdsUnsavedWork()).toBe(false);

    await type('input', 'new-address');

    expect(holdsUnsavedWork()).toBe(true);
  });

  it('on the new resume page', async () => {
    const wrapper = await mount(NewResumePage, {
      route: '/app/new?template=classic-serif',
    });
    await vi.waitFor(() => expect(
      wrapper.find('[data-action="new-resume-title"]').exists(),
    ).toBe(true));
    expect(holdsUnsavedWork()).toBe(false);

    await wrapper.get('[data-action="new-resume-title"]').setValue('My CV');

    expect(holdsUnsavedWork()).toBe(true);
  });
});
