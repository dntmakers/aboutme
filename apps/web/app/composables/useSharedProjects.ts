import { computed, shallowRef, watch, type Ref } from 'vue';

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

export interface SharedProjects {
  readonly shared: Readonly<Ref<ReadonlySet<string>>>;
  readonly checking: Readonly<Ref<ReadonlySet<string>>>;
}

export function useSharedProjects(
  inputs: SharedProjectsInputs,
): SharedProjects {
  const library = inputs.library ?? createProjectLibrary();
  const answers = shallowRef<ReadonlyMap<string, boolean>>(new Map());
  let generation = 0;

  const wanted = computed(() => inputs.active() && inputs.live()
    ? [...new Set(inputs.projectIds())].sort()
    : []);
  const shared = computed(() => new Set(
    wanted.value.filter((id) => answers.value.get(id) === true)));
  const checking = computed(() => new Set(
    wanted.value.filter((id) => !answers.value.has(id))));

  async function check(ids: readonly string[]): Promise<void> {
    generation += 1;
    const mine = generation;
    answers.value = new Map(
      [...answers.value].filter(([id]) => ids.includes(id)));
    if (ids.length === 0) return;
    const [published, ...linked] = await Promise.all([
      library.published().catch(() => null),
      ...ids.map((id) => library.linkedTo(id).catch(() => null)),
    ]);
    if (mine !== generation) return;
    answers.value = new Map(ids.map((id, index) => [id, revealsAcrossResumes(
      inputs.resumeId, linked[index] ?? null, published)]));
  }

  watch(() => wanted.value.join(' '),
    () => void check(wanted.value), { immediate: true });
  return { shared, checking };
}
