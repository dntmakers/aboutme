import { computed, nextTick, watch, type ComputedRef, type Ref } from 'vue';

import type { ProjectAuth, ProjectsApi } from '../../composables/projectsApi';
import {
  useProjectProposals,
} from '../../composables/useProjectProposals';
import type { ProjectEditorController } from '../../composables/useProjects';
import { projectName, type Project } from './projectDocument';
import type { ProjectResumesController } from './projectResumesState';

let deletedName: string | null = null;

export function takeDeletedByAccept(): string | null {
  const name = deletedName;
  deletedName = null;
  return name;
}

export interface ProjectReviewInputs {
  readonly projectId: string;
  readonly editor: ProjectEditorController;
  readonly resumes: Pick<ProjectResumesController, 'view' | 'linked'>;
  readonly blocked: ComputedRef<boolean>;
  readonly enabled: Readonly<Ref<boolean>>;
  readonly providerLogin: Readonly<Ref<boolean>>;
  readonly untitled: () => string;
  readonly openFirst: boolean;
  readonly api: ProjectsApi;
  readonly auth: ProjectAuth;
  readonly leave: () => unknown;
}

export function useProjectReview(inputs: ProjectReviewInputs) {
  const { editor, resumes } = inputs;
  const proposals = useProjectProposals({
    projectId: inputs.projectId,
    project: () => editor.loaded.value,
    blocked: () => inputs.blocked.value,
    enabled: inputs.enabled,
    providerLogin: inputs.providerLogin,
    projects: inputs.api,
    auth: inputs.auth,
    onAccepted: (project) => editor.adoptSaved(project),
    onDeleted: (project: Project) => {
      deletedName = projectName(project).trim() || inputs.untitled();
      return inputs.leave();
    },
    onProjectStale: () => editor.reload(),
    onProjectMissing: async () => {
      const read = await inputs.api.read(inputs.projectId);
      if (read.kind === 'failed' && read.failure === 'not-found') {
        editor.view.value = 'not-found';
      }
    },
    onSessionLost: () => {
      editor.notice.value = 'session-lost';
    },
  });

  const publicTitles = computed<readonly string[]>(() => {
    const list = proposals.list.value;
    const view = resumes.view.value;
    if (list.kind !== 'ready') return [];
    return list.publishedResumeIds.map((id) => {
      const resume = view.kind === 'ready'
        ? view.items.find((item) => item.id === id)
        : undefined;
      return resume?.title ?? '…';
    });
  });
  const section = computed(() => ({
    list: proposals.list.value,
    publicTitles: publicTitles.value,
    linkedCount: resumes.linked.value.size,
    cards: proposals.cards.value,
    acceptBlocked: inputs.blocked.value,
    locked: proposals.busy.value || proposals.coolingDown.value,
    banner: proposals.banner.value,
    status: proposals.status.value,
    focusRequest: proposals.focusRequest.value,
  }));
  const dialog = computed(() => {
    const asked = proposals.confirmation.value;
    return {
      open: asked !== null,
      kind: asked?.kind ?? 'delete' as const,
      proposedSlug: asked?.kind === 'address' ? asked.slug : undefined,
      project: editor.loaded.value,
      linkedCount: resumes.linked.value.size,
      action: proposals.dialogAction,
    };
  });

  if (inputs.openFirst) {
    const stop = watch(
      () => editor.view.value === 'ready'
        && proposals.list.value.kind === 'ready',
      async (ready) => {
        if (!ready) return;
        await nextTick();
        stop();
        document.getElementById('project-proposals')?.scrollIntoView();
      },
      { flush: 'post' },
    );
  }

  return { proposals, section, dialog };
}
