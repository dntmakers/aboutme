<script setup lang="ts">
import { ChevronDown } from '@lucide/vue';
import { computed, nextTick, provide, ref } from 'vue';
import { Button } from '@/components/ui/button';
import {
  Collapsible,
  CollapsibleContent,
  CollapsibleTrigger,
} from '@/components/ui/collapsible';
import {
  Sheet,
  SheetClose,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from '@/components/ui/sheet';
import AppLogo from '../app/AppLogo.vue';
import AppSheetContent from '../app/AppSheetContent.vue';
import IconButton from '../app/IconButton.vue';
import StateMark from '../app/StateMark.vue';

import type { ResumeEditorActions } from '../../composables/useResumeEditor';
import { useEditorHistory } from '../../composables/useEditorHistory';
import { useStamp } from '../../composables/useStamp';
import { useEditorProposals } from '../../composables/useEditorProposals';
import { useEditorOutline } from '../../composables/useEditorOutline';
import { useFeedbackLink } from '../../composables/useFeedbackLink';
import { useFeedbackSession } from '../../composables/useFeedbackSession';
import { linkedEntry, type EntryLocation } from '../../editor/projectLinks';
import { canonicalPublicPath } from '../../editor/publishApi';
import type { SaveState } from '../../editor/types';
import { WaitingNoticesKey } from '../../editor/proposals/waiting';
import type { ResumeRecord } from '../../stores/resumes';
import { saveState as recordSaveState } from '../../stores/resumeRecord';
import AccountMenu from '../app/AccountMenu.vue';
import CustomizationPanel from './customization/CustomizationPanel.vue';
import PersonalDetailsPanel from './forms/PersonalDetailsPanel.vue';
import SectionPanel from './forms/SectionPanel.vue';
import FeedbackPanel from './feedback/FeedbackPanel.vue';
import HistoryPanel from './history/HistoryPanel.vue';
import HistoryPreview from './history/HistoryPreview.vue';
import PhotoPanel from './photo/PhotoPanel.vue';
import StructurePanel from './structure/StructurePanel.vue';
import TemplatePanel from './templates/TemplatePanel.vue';
import type { OpenablePlace } from './proposals/proposalFormat';
import ProposalsPanel from './proposals/ProposalsPanel.vue';
import WaitingLink from './proposals/WaitingLink.vue';
import EditorRail from './EditorRail.vue';
import ConflictPanel from './ConflictPanel.vue';
import HeldWriteAlert from './HeldWriteAlert.vue';
import SealRing from './SealRing.vue';
import SessionCheckBanner from './SessionCheckBanner.vue';
import SessionLostDialog from './SessionLostDialog.vue';
import type { SessionCheck } from '../../composables/sessionCheck';
import LanguageTwinReview from './LanguageTwinReview.vue';
import EditorPreview from './EditorPreview.vue';
import EditorRegionTabs from './EditorRegionTabs.vue';
import ErrorSummary from './ErrorSummary.vue';
import PanelResizeHandle from './PanelResizeHandle.vue';
import SaveStatus from './SaveStatus.vue';
import PublishDialog from './PublishDialog.vue';
import PDFDownloadButton from './PDFDownloadButton.vue';
import { useFieldDrafts } from '../../composables/useFieldDrafts';
import { editorShellCopy } from '../../i18n/editor-shell';
import LocaleToggle from '../app/LocaleToggle.vue';

type InspectorPanel
  = | { readonly kind: 'personal' }
    | { readonly kind: 'section'; readonly key: string }
    | { readonly kind: 'structure' }
    | { readonly kind: 'customization' }
    | { readonly kind: 'templates' }
    | { readonly kind: 'photo' }
    | { readonly kind: 'feedback' }
    | { readonly kind: 'history' }
    | { readonly kind: 'proposals' };

const props = defineProps<{
  readonly actions: ResumeEditorActions;
  readonly record: ResumeRecord;
  readonly sessionCheck?: SessionCheck;
}>();
const { locale } = useLocale();
const copy = computed(() => editorShellCopy[locale.value]);

const outlineRowClass
  = 'h-[38px] w-full justify-start gap-2.5 px-3 has-[>svg]:px-3 '
    + 'font-semibold aria-[current=page]:bg-accent '
    + 'aria-[current=page]:font-bold';

const inspector = ref<InspectorPanel>({ kind: 'personal' });
const narrowRegion = ref<'editor' | 'preview'>('editor');
const outlineOpen = ref(true);
const publishOpen = ref(false);
const zoom = ref<'fit' | 'full'>('fit');
const outlineNav = ref<HTMLElement | null>(null);
function onSheetOpenAutoFocus(event: Event): void {
  event.preventDefault();
  outlineNav.value?.querySelector<HTMLElement>('button')?.focus();
}

const document = computed(() => props.record.current.document);
const publicLink = computed(() =>
  props.record.accepted.metadata.live
    ? canonicalPublicPath(props.record.accepted.metadata.slug)
    : null,
);
const { displayLink, stampState } = useStamp(publicLink);
const outline = useEditorOutline(document, copy);
const selectedSection = computed(() =>
  inspector.value.kind === 'section'
    ? document.value.content[inspector.value.key]
    : undefined,
);
const photoUrl = computed(() => {
  const read = props.record.photoRead;
  const key = document.value.personalDetails.photo?.key;
  return read.kind === 'ready' && read.binding === key
    ? read.dataUrl
    : undefined;
});
const issues = computed(() => Object.values(props.record.issues).flat());
const drafts = useFieldDrafts();
const saveState = computed<SaveState>(() => {
  const recorded = recordSaveState(props.record);
  const state = recorded === 'saved' && (drafts?.count.value ?? 0) > 0
    ? 'dirty'
    : recorded;
  const waiting = state === 'dirty' || state === 'saving';
  return waiting && props.sessionCheck?.failing.value ? 'retrying' : state;
});

const {
  history,
  preview: historyPreview,
  restoreBlocked,
  previewingVersion,
  openHistory,
  leaveHistory,
  escapeHistory,
} = useEditorHistory({
  inspector,
  narrowRegion,
  saveState,
  record: () => props.record,
  sessionCheckFailing: () => props.sessionCheck?.failing.value === true,
  actions: props.actions,
});

const selectedEntry = ref<string>();

function selectOutline(key: string): void {
  selectedEntry.value = undefined;
  inspector.value
    = key === 'personal' ? { kind: 'personal' } : { kind: 'section', key };
}

function selectEntry(location: EntryLocation): void {
  inspector.value = { kind: 'section', key: location.sectionKey };
  selectedEntry.value = location.entryId;
}

const route = useRoute();
const {
  proposals,
  enabled: changeReview,
  pending: pendingCount,
  railStatus,
  panel: proposalsPanel,
  waiting,
  openProposals,
  visitPlace,
  showChange,
} = useEditorProposals({
  inspector,
  saveState,
  record: () => props.record,
  sessionCheckFailing: () => props.sessionCheck?.failing.value === true,
  actions: props.actions,
  openFirst: route.query.panel === 'proposals',
});
provide(WaitingNoticesKey, {
  places: waiting,
  show: (changeId) => void showChange(changeId),
});

async function openPlace(
  { sectionKey, entryId }: OpenablePlace,
  changeId: string,
): Promise<void> {
  visitPlace(changeId);
  if (entryId !== null) {
    selectEntry({ sectionKey, entryId });
    return;
  }
  selectOutline(sectionKey);
  await nextTick();
  const section = globalThis.document.querySelector<HTMLElement>(
    `[data-section-key="${CSS.escape(sectionKey)}"]`);
  section?.closest('[data-region="inspector"]')?.scrollTo?.({ top: 0 });
  section?.focus({ preventScroll: true });
}

async function openWaiting(): Promise<void> {
  openProposals();
  await nextTick();
  globalThis.document.querySelector<HTMLElement>(
    '[data-action="open-proposals"]')?.focus();
}

useFeedbackLink(() => (inspector.value = { kind: 'feedback' }));
const feedback = useFeedbackSession(props.record.accepted.metadata.id);
const openedProject = route.query.project;
const opened = typeof openedProject === 'string'
  ? linkedEntry(document.value, openedProject)
  : undefined;
if (opened !== undefined) selectEntry(opened);

async function focusIssue(path: string): Promise<void> {
  const sectionMatch = path.match(/(?:content[./])([^./]+)/);
  if (sectionMatch?.[1] !== undefined) {
    inspector.value = { kind: 'section', key: sectionMatch[1] };
  } else if (path.includes('customization')) {
    inspector.value = { kind: 'customization' };
  } else {
    inspector.value = { kind: 'personal' };
  }
  await nextTick();
  [...globalThis.document.querySelectorAll<HTMLElement>('[data-issue]')]
    .find((element) => element.dataset.issue === path)
    ?.click();
}

function openInspector(
  target:
    | { readonly kind: 'section'; readonly key: string }
    | { readonly kind: 'structure' | 'templates' | 'photo' },
): void {
  inspector.value = target;
}
</script>

<template>
  <main
    :class="[
      'editor-shell grid min-h-dvh max-h-dvh',
      'grid-cols-[4rem_16.5rem_minmax(29.5rem,1fr)_var(--panel-width,22rem)]',
      'grid-rows-[4rem_minmax(0,1fr)] overflow-hidden bg-editor-canvas',
      'text-foreground max-[72rem]:grid-cols-[16.5rem_minmax(0,1fr)]',
      'max-[42rem]:grid-cols-[minmax(0,1fr)]',
      'max-[42rem]:grid-rows-[6rem_minmax(0,1fr)]',
    ]"
  >
    <header
      class="editor-topbar col-span-full flex h-16 min-w-0 items-center
        gap-4 border-b border-border bg-background px-4 max-[56rem]:gap-2
        max-[42rem]:h-24 max-[42rem]:flex-col max-[42rem]:gap-0
        max-[42rem]:px-2 max-[42rem]:py-2"
      data-region="topbar"
    >
      <div
        class="contents max-[42rem]:flex max-[42rem]:min-w-0
          max-[42rem]:flex-1 max-[42rem]:self-stretch max-[42rem]:items-center
          max-[42rem]:gap-1"
        data-editor-topbar-row="identity"
      >
        <NuxtLink
          class="editor-brand flex shrink-0 items-center rounded-md"
          to="/app/resumes"
        >
          <AppLogo
            size="sm"
            class="max-[56rem]:hidden"
          />
          <AppLogo
            mark-only
            size="sm"
            class="min-[56rem]:hidden"
          />
        </NuxtLink>
        <span
          aria-hidden="true"
          class="h-5 border-l max-[42rem]:hidden"
        />
        <h1
          class="-mt-[0.3em] min-w-0 truncate pt-[0.3em] text-sm
            font-semibold max-[42rem]:hidden"
          data-resume-title
        >
          {{ record.current.metadata.title }}
        </h1>
        <SaveStatus
          class="shrink-0 max-[42rem]:min-w-0"
          data-testid="save-status"
          :state="saveState"
        />
        <StateMark
          v-if="displayLink !== null"
          class="max-[42rem]:hidden"
          :data-stamp="stampState === 'idle' ? undefined : stampState"
          data-testid="public-mark"
          :link="displayLink"
          new-tab
          state="public"
        />
        <span class="flex-1" />
        <LocaleToggle
          :label="copy.localeLabel"
          test-id="workspace-locale"
          @pointerdown.prevent
        />
      </div>
      <div
        class="contents max-[42rem]:flex max-[42rem]:min-w-0
          max-[42rem]:flex-1 max-[42rem]:self-stretch max-[42rem]:items-center
          max-[42rem]:justify-end max-[42rem]:gap-1"
        data-editor-topbar-row="actions"
      >
        <div
          class="flex items-center"
        >
          <PDFDownloadButton
            :controller="actions.downloadPdf"
            :page-format="document.customization.pageFormat"
          />
        </div>
        <Button
          class="editor-publish-action"
          data-action="publish"
          size="sm"
          type="button"
          variant="seal"
          @click="publishOpen = true"
        >
          <SealRing />
          {{ copy.publish }}
        </Button>
        <div
          class="editor-account-actions flex items-center"
          data-region="account-actions"
        >
          <AccountMenu tooltip-side="bottom" />
        </div>
      </div>
    </header>

    <PublishDialog
      :open="publishOpen"
      :actions="actions"
      :record="record"
      :photo-url="photoUrl"
      :waiting-changes="pendingCount"
      @close="publishOpen = false"
      @focus-issue="focusIssue"
    />

    <EditorRail
      :active="inspector.kind"
      :change-review="changeReview"
      :narrow-active="narrowRegion === 'editor'"
      :announcement="railStatus"
      :pending="pendingCount"
      :resume-id="record.accepted.metadata.id"
      @open-history="openHistory"
      @open-proposals="openProposals"
      @select="inspector = { kind: $event }"
    />

    <aside
      class="editor-outline col-start-2 row-start-2 flex min-w-0 flex-col
        overflow-auto border-r border-border bg-background
        max-[72rem]:col-start-1
        max-[72rem]:row-start-2 max-[72rem]:w-full max-[72rem]:max-w-[38rem]
        max-[72rem]:data-[narrow-active=false]:pointer-events-none
        max-[72rem]:data-[narrow-active=false]:invisible max-[72rem]:pb-16
        max-[42rem]:hidden"
      data-region="outline"
      data-responsive-region="editor"
      :data-narrow-active="narrowRegion === 'editor'"
    >
      <Collapsible
        v-model:open="outlineOpen"
        class="flex min-h-0 flex-1 flex-col max-[72rem]:min-h-fit"
      >
        <div class="flex items-center justify-between p-4">
          <h2 class="text-base font-semibold">
            {{ copy.resume }}
          </h2>
          <div class="flex items-center gap-1">
            <CollapsibleTrigger as-child>
              <IconButton
                :label="copy.toggleOutline"
                size="icon-sm"
              >
                <ChevronDown
                  aria-hidden="true"
                  :class="outlineOpen ? '' : '-rotate-90'"
                />
              </IconButton>
            </CollapsibleTrigger>
            <IconButton
              :label="copy.addSection"
              size="icon-sm"
              @click="inspector = { kind: 'structure' }"
            >
              +
            </IconButton>
          </div>
        </div>
        <CollapsibleContent class="flex min-h-0 flex-1 flex-col">
          <nav
            :aria-label="copy.resumeOutline"
            class="grid gap-1 px-2"
          >
            <Button
              v-for="item in outline"
              :key="item.key"
              :aria-current="
                (inspector.kind === 'section' && inspector.key === item.key)
                  || (inspector.kind === 'personal'
                    && item.key === 'personal')
                  ? 'page'
                  : undefined
              "
              :data-outline-key="item.key"
              :class="outlineRowClass"
              variant="ghost"
              @click="selectOutline(item.key)"
            >
              <component
                :is="item.icon"
                :size="18"
                aria-hidden="true"
                class="text-muted-foreground"
                :data-icon-key="item.iconKey"
                data-outline-icon
              />
              <span class="truncate">{{ item.label }}</span>
            </Button>
          </nav>
          <Button
            class="mx-4 mt-auto mb-4"
            variant="outline"
            @click="inspector = { kind: 'structure' }"
          >
            + {{ copy.addSection }}
          </Button>
        </CollapsibleContent>
      </Collapsible>
    </aside>

    <div
      class="editor-preview-region relative col-start-3 row-start-2 grid
        min-w-0 grid-rows-[minmax(0,1fr)] overflow-hidden bg-editor-canvas
        max-[72rem]:col-span-2 max-[72rem]:col-start-1 max-[72rem]:row-start-2
        max-[72rem]:data-[narrow-active=false]:pointer-events-none
        max-[72rem]:data-[narrow-active=false]:invisible
        min-[42rem]:max-[72rem]:pb-16"
      data-region="preview"
      data-responsive-region="preview"
      :data-narrow-active="narrowRegion === 'preview'"
    >
      <HistoryPreview
        v-if="previewingVersion"
        ref="historyPreview"
        :controller="history"
        :photo-read="record.photoRead"
        :photo-url="photoUrl"
        :record="record"
        :restore-blocked="restoreBlocked"
        @back="leaveHistory"
        @escape="escapeHistory"
      />
      <EditorPreview
        v-else
        :active="narrowRegion === 'preview'"
        :document="document"
        :lng="record.current.metadata.lng"
        :pdf-controller="actions.downloadPdf"
        :photo-read="record.photoRead"
        :photo-url="photoUrl"
        :zoom="zoom"
      />
    </div>

    <PanelResizeHandle />
    <aside
      class="editor-inspector relative col-start-4 row-start-2 min-w-0
        overflow-auto border-l border-border bg-background p-4
        max-[72rem]:col-start-2
        max-[72rem]:row-start-2 max-[72rem]:ml-0 max-[72rem]:w-full
        max-[72rem]:max-w-none max-[72rem]:pt-20 max-[42rem]:col-start-1
        max-[42rem]:w-full max-[42rem]:max-w-none max-[72rem]:pb-24
        max-[72rem]:data-[narrow-active=false]:pointer-events-none
        max-[72rem]:data-[narrow-active=false]:invisible"
      data-region="inspector"
      data-responsive-region="editor"
      :data-narrow-active="narrowRegion === 'editor'"
    >
      <WaitingLink
        v-if="changeReview && pendingCount > 0
          && inspector.kind !== 'proposals'"
        class="mb-2"
        :count="pendingCount"
        @open="openWaiting"
      />
      <Sheet v-if="inspector.kind !== 'proposals'">
        <SheetTrigger as-child>
          <Button
            class="mb-4 w-full justify-between min-[42rem]:hidden"
            data-action="open-sections"
            type="button"
            variant="outline"
          >
            {{ copy.sections }}
            <ChevronDown aria-hidden="true" />
          </Button>
        </SheetTrigger>
        <AppSheetContent
          class="w-[calc(100%-2rem)] max-w-sm"
          :close-label="copy.close"
          side="left"
          @open-auto-focus="onSheetOpenAutoFocus"
        >
          <SheetHeader>
            <SheetTitle>{{ copy.resume }}</SheetTitle>
            <LocaleToggle
              :label="copy.localeLabel"
              @pointerdown.prevent
            />
          </SheetHeader>
          <nav
            ref="outlineNav"
            :aria-label="copy.resumeSections"
            class="grid min-h-0 gap-1 overflow-y-auto px-2 py-1"
          >
            <SheetClose
              v-for="item in outline"
              :key="item.key"
              as-child
            >
              <Button
                :aria-current="
                  (inspector.kind === 'section' && inspector.key === item.key)
                    || (inspector.kind === 'personal'
                      && item.key === 'personal')
                    ? 'page'
                    : undefined
                "
                :data-outline-key="item.key"
                :class="outlineRowClass"
                type="button"
                variant="ghost"
                @click="selectOutline(item.key)"
              >
                <component
                  :is="item.icon"
                  :size="18"
                  aria-hidden="true"
                  class="text-muted-foreground"
                  :data-icon-key="item.iconKey"
                  data-outline-icon
                />
                <span class="truncate">{{ item.label }}</span>
              </Button>
            </SheetClose>
          </nav>
          <SheetClose as-child>
            <Button
              class="mx-4 mt-auto mb-4"
              type="button"
              variant="outline"
              @click="inspector = { kind: 'structure' }"
            >
              + {{ copy.addSection }}
            </Button>
          </SheetClose>
        </AppSheetContent>
      </Sheet>
      <ErrorSummary
        :issues="issues"
        @focus-issue="focusIssue"
      />
      <ConflictPanel
        :actions="actions"
        :conflicts="record.conflicts"
        @open-inspector="openInspector"
      />
      <SessionCheckBanner
        v-if="sessionCheck?.failing.value"
        :session-check="sessionCheck"
      />
      <HeldWriteAlert
        v-else
        :actions="actions"
        :record="record"
      />
      <KeepAlive include="ProposalsPanel">
        <PersonalDetailsPanel
          v-if="inspector.kind === 'personal'"
          :actions="actions"
          :lng="record.current.metadata.lng"
          :personal="document.personalDetails"
        />
        <SectionPanel
          v-else-if="
            inspector.kind === 'section' && selectedSection !== undefined
          "
          :actions="actions"
          :section="selectedSection"
          :section-key="inspector.key"
          :selected-entry-id="selectedEntry"
          @select-entry="selectEntry"
        />
        <StructurePanel
          v-else-if="inspector.kind === 'structure'"
          :actions="actions"
          @open-section="selectOutline"
        />
        <CustomizationPanel
          v-else-if="inspector.kind === 'customization'"
          :actions="actions"
          :record="record"
        />
        <TemplatePanel
          v-else-if="inspector.kind === 'templates'"
          :actions="actions"
          :record="record"
        />
        <PhotoPanel
          v-else-if="inspector.kind === 'photo'"
          :actions="actions"
          :record="record"
        />
        <FeedbackPanel
          v-else-if="inspector.kind === 'feedback'"
          :record="record"
          :session="feedback"
          @open-part="
            (key, entryId) => entryId === null
              ? selectOutline(key)
              : selectEntry({ sectionKey: key, entryId })
          "
          @open-publish="publishOpen = true"
        />
        <HistoryPanel
          v-else-if="inspector.kind === 'history'"
          :controller="history"
          :record="record"
          :restore-blocked="restoreBlocked"
          @escape="escapeHistory"
        />
        <ProposalsPanel
          v-else-if="inspector.kind === 'proposals'"
          v-bind="proposalsPanel"
          @accept="proposals.accept"
          @accept-all="proposals.openAcceptAll"
          @cancel-all="proposals.closeDialog"
          @confirm-all="proposals.confirmAll"
          @dismiss="proposals.reject"
          @focus-handled="proposals.ackFocus"
          @open-history="openHistory"
          @open-place="openPlace"
          @open-publish="publishOpen = true"
          @reject="proposals.reject"
          @reject-all="proposals.openRejectAll"
          @retry-load="proposals.reload"
        />
      </KeepAlive>
    </aside>

    <EditorRegionTabs
      v-model="narrowRegion"
      :waiting="pendingCount"
    />

    <SessionLostDialog
      :actions="actions"
      :open="record.sessionLost"
    />
    <LanguageTwinReview
      :resume-id="record.accepted.metadata.id"
      :title="record.current.metadata.title"
    />
  </main>
</template>
