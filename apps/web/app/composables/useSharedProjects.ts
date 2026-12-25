import { shallowRef, watch, type Ref } from 'vue';

import {
  createProjectLibrary,
  type ProjectLibrary,
} from '../components/editor/forms/projectLibrary';
import { revealsAcrossResumes } from '../editor/projectLinks';

export interface SharedProjectsInputs {
  readonly resumeId: string;
  readonly live: () => boolean;
  readonly active: () => boolean;
  readonly projectIds: () => readonly string[];
  readonly library?: Pick<ProjectLibrary, 'published' | 'linkedTo'>;
}

export function useSharedProjects(
  inputs: SharedProjectsInputs,
): Readonly<Ref<ReadonlySet<string>>> {
  const library = inputs.library ?? createProjectLibrary();
  const shared = shallowRef<ReadonlySet<string>>(new Set());
  let generation = 0;

  watch(
    () => inputs.active() && inputs.live()
      ? [...new Set(inputs.projectIds())].sort().join(' ')
      : '',
    async (key) => {
      generation += 1;
      const mine = generation;
      const ids = key === '' ? [] : key.split(' ');
      shared.value = new Set(ids.filter((id) => shared.value.has(id)));
      if (ids.length === 0) return;
      const [published, ...linked] = await Promise.all([
        library.published(),
        ...ids.map((id) => library.linkedTo(id)),
      ]);
      if (mine !== generation) return;
      shared.value = new Set(ids.filter((_, index) =>
        revealsAcrossResumes(
          inputs.resumeId, linked[index] ?? null, published)));
    },
    { immediate: true },
  );
  return shared;
}
