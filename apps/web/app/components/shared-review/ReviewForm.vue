<script setup lang="ts">
import { Plus } from '@lucide/vue';
import { computed, nextTick, ref } from 'vue';

import ConfirmDialog from '@/components/app/ConfirmDialog.vue';
import FormField from '@/components/app/FormField.vue';
import StatusBanner from '@/components/app/StatusBanner.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import type { SharedReviewController } from '../../composables/useSharedReview';
import type { Locale } from '../../i18n/locale';
import { publishCopy } from '../../i18n/publish';
import { resumeListCopy } from '../../i18n/resume-list';
import { sharedReviewCopy } from '../../i18n/shared-review';
import { shellCopy } from '../../i18n/shell';
import type { PartOption } from '../../shared-review/anchors';
import {
  bodyField,
  NAME_FIELD,
  OVERALL_FIELD,
  partField,
} from '../../shared-review/draft';
import {
  COMMENTS_MAX,
  NAME_LIMIT,
  OVERALL_LIMIT,
} from '../../shared-review/textRules';
import { formatAbsolute } from '../editor/history/historyFormat';
import { counterText, errorText, fieldId } from './fieldText';
import ReviewCommentField from './ReviewCommentField.vue';

const props = defineProps<{
  readonly controller: SharedReviewController;
  readonly options: readonly PartOption[];
  readonly locale: Locale;
}>();

const {
  banner,
  bannerId,
  closed,
  deleteFailed,
  deleting,
  draft,
  errors,
  full,
  review,
  saving,
  status,
  waiting,
} = props.controller;

const copy = computed(() => sharedReviewCopy[props.locale]);
const cancelLabel = computed(() => publishCopy[props.locale].cancel);
const root = ref<HTMLFormElement | null>(null);
const confirmDelete = ref(false);
const confirmLoad = ref(false);

const nameError = computed(
  () => errorText(copy.value, errors.value[NAME_FIELD]),
);
const overallError = computed(
  () => errorText(copy.value, errors.value[OVERALL_FIELD]),
);
const links = computed(() => {
  const fields = [
    { path: NAME_FIELD, label: copy.value.name },
    { path: OVERALL_FIELD, label: copy.value.overall },
    ...draft.value.comments.flatMap((comment, index) => [
      {
        path: partField(comment.key),
        label: `${copy.value.commentLabel(index + 1)}, ${copy.value.part}`,
      },
      {
        path: bodyField(comment.key),
        label: copy.value.commentLabel(index + 1),
      },
    ]),
  ];
  return fields.flatMap(({ path, label }) => {
    const message = errorText(copy.value, errors.value[path]);
    return message === undefined
      ? []
      : [{ id: fieldId(path), text: `${label}: ${message}` }];
  });
});
const count = computed(
  () => `${draft.value.comments.length} / ${COMMENTS_MAX}`,
);
const savedLine = computed(() => {
  const stored = review.value;
  if (stored === null) return null;
  const now = new Date();
  const expires = new Date(stored.expiresAt);
  return [
    copy.value.savedAt(formatAbsolute(stored.updatedAt, props.locale, now)),
    copy.value.expiresAt(resumeListCopy[props.locale].relativeTime.date(
      expires.getDate(),
      expires.getMonth() + 1,
      expires.getFullYear(),
    )),
  ];
});
const submitLabel = computed(() => {
  if (saving.value) return copy.value.sending;
  return review.value === null ? copy.value.send : copy.value.save;
});
const statusText = computed(
  () => (status.value === null ? '' : copy.value[status.value]),
);

function focusId(id: string): void {
  root.value?.querySelector<HTMLElement>(`#${CSS.escape(id)}`)?.focus();
}

async function add(): Promise<void> {
  const key = props.controller.addComment();
  if (key === null) return;
  await nextTick();
  focusId(fieldId(partField(key)));
}

async function removeComment(key: string): Promise<void> {
  const next = props.controller.removeComment(key);
  await nextTick();
  if (next !== null) focusId(fieldId(partField(next)));
  else {
    root.value
      ?.querySelector<HTMLElement>('[data-action="review-add-comment"]')
      ?.focus();
  }
}

function setPart(key: string, value: string): void {
  const comment = draft.value.comments.find((item) => item.key === key);
  if (comment !== undefined) comment.part = value;
}

function setBody(key: string, value: string): void {
  const comment = draft.value.comments.find((item) => item.key === key);
  if (comment !== undefined) comment.body = value;
}

async function remove(): Promise<void> {
  if (await props.controller.remove()) confirmDelete.value = false;
}

function loadSaved(): void {
  confirmLoad.value = false;
  void props.controller.loadSaved();
}
</script>

<template>
  <form
    ref="root"
    :aria-busy="saving || undefined"
    class="grid gap-6 rounded-[var(--radius-card)] border border-border
      bg-card p-6 max-[42rem]:p-4"
    data-testid="review-form"
    novalidate
    @submit.prevent="controller.send()"
  >
    <StatusBanner
      v-if="banner === 'sent' || banner === 'updated'"
      :key="bannerId"
      data-banner="saved"
      focus-on-mount
      kind="success"
    >
      {{ banner === 'sent' ? copy.sent : copy.updated }}
    </StatusBanner>
    <StatusBanner
      v-else-if="banner !== null"
      :key="`error-${bannerId}`"
      :data-banner="banner"
      :focus-on-mount="banner === 'fixErrors'"
      kind="error"
    >
      <template v-if="banner === 'fixErrors'">
        {{ copy.fixErrors }}
        <ul class="mt-2 grid gap-1">
          <li
            v-for="link in links"
            :key="link.id"
          >
            <a
              class="underline underline-offset-4"
              data-error-link
              :href="`#${link.id}`"
              @click.prevent="focusId(link.id)"
            >{{ link.text }}</a>
          </li>
        </ul>
      </template>
      <template v-else-if="banner === 'changed'">
        {{ copy.changed }}
        <span class="mt-2 flex flex-wrap gap-2">
          <Button
            data-action="review-load-saved"
            size="sm"
            type="button"
            variant="outline"
            @click="confirmLoad = true"
          >{{ copy.loadSaved }}</Button>
          <Button
            data-action="review-keep-mine"
            size="sm"
            type="button"
            variant="outline"
            @click="controller.keepMine()"
          >{{ copy.keepMine }}</Button>
        </span>
      </template>
      <template v-else-if="banner === 'accountFull'">
        {{ copy.accountFull }}
        <NuxtLink
          class="underline underline-offset-4"
          to="/app/reviews"
        >{{ copy.written }}</NuxtLink>
      </template>
      <template v-else-if="banner === 'sessionEnded'">
        {{ copy.sessionEnded }}
        <a
          class="underline underline-offset-4"
          data-action="review-sign-in"
          href="/login"
          rel="noopener noreferrer"
          target="_blank"
        >{{ shellCopy[locale].signIn }}</a>
      </template>
      <template v-else>
        {{ copy[banner] }}
      </template>
    </StatusBanner>

    <fieldset
      class="grid gap-6"
      :disabled="saving"
    >
      <FormField
        :id="fieldId(NAME_FIELD)"
        v-slot="{ id, describedBy, invalid }"
        :error="nameError"
        :hint="copy.nameHint"
        :label="copy.name"
        name="reviewerName"
        required
      >
        <Input
          :id="id"
          :aria-describedby="describedBy"
          :aria-invalid="invalid"
          autocomplete="off"
          data-review-name
          :maxlength="NAME_LIMIT"
          :model-value="draft.name"
          required
          @update:model-value="(value) => { draft.name = String(value); }"
        />
      </FormField>
      <FormField
        :id="fieldId(OVERALL_FIELD)"
        v-slot="{ id, describedBy, invalid }"
        :error="overallError"
        :hint="copy.overallHint"
        :label="copy.overall"
        name="overall"
      >
        <Textarea
          :id="id"
          :aria-describedby="describedBy"
          :aria-invalid="invalid"
          data-review-overall
          :model-value="draft.overall.body"
          :rows="4"
          @update:model-value="
            (value) => { draft.overall.body = String(value); }
          "
        />
        <p
          v-if="counterText(draft.overall.body, OVERALL_LIMIT)"
          class="text-xs text-muted-foreground"
          data-counter
        >
          {{ counterText(draft.overall.body, OVERALL_LIMIT) }}
        </p>
      </FormField>

      <section
        aria-labelledby="review-comments-title"
        class="grid gap-3"
      >
        <div class="flex items-baseline justify-between gap-2">
          <h2
            id="review-comments-title"
            class="text-xl font-bold"
          >
            {{ copy.commentsTitle }}
          </h2>
          <span
            class="text-sm text-muted-foreground"
            data-comment-count
          >{{ count }}</span>
        </div>
        <ReviewCommentField
          v-for="(comment, index) in draft.comments"
          :key="comment.key"
          :comment="comment"
          :errors="errors"
          :locale="locale"
          :number="index + 1"
          :options="options"
          @remove="removeComment(comment.key)"
          @update:body="(value) => setBody(comment.key, value)"
          @update:part="(value) => setPart(comment.key, value)"
        />
        <Button
          class="justify-self-start rounded-full"
          data-action="review-add-comment"
          :disabled="full"
          type="button"
          variant="outline"
          @click="add"
        >
          <Plus aria-hidden="true" />
          {{ copy.addComment }}
        </Button>
        <p
          v-if="full"
          class="text-sm text-muted-foreground"
          data-comments-full
        >
          {{ copy.commentsFull }}
        </p>
      </section>
    </fieldset>

    <div class="grid gap-3">
      <p
        v-if="savedLine !== null"
        class="flex flex-wrap gap-x-4 text-sm text-muted-foreground"
        data-saved-line
      >
        <span>{{ savedLine[0] }}</span>
        <span>{{ savedLine[1] }}</span>
      </p>
      <p class="text-sm text-muted-foreground">
        {{ copy.privacyNote }}
      </p>
      <div class="flex flex-wrap gap-3">
        <Button
          v-if="!closed"
          class="h-12 rounded-full max-[42rem]:w-full"
          data-action="review-send"
          :disabled="saving || waiting"
          type="submit"
        >
          {{ submitLabel }}
        </Button>
        <Button
          v-if="review !== null"
          class="h-12 rounded-full max-[42rem]:w-full"
          data-action="review-delete"
          :disabled="saving"
          type="button"
          variant="destructive"
          @click="confirmDelete = true"
        >
          {{ copy.delete }}
        </Button>
      </div>
    </div>
    <p
      aria-live="polite"
      class="sr-only"
      data-review-status
      role="status"
    >
      {{ statusText }}
    </p>

    <ConfirmDialog
      :busy="deleting"
      :cancel-label="cancelLabel"
      confirm-action="review-delete-confirm"
      :confirm-label="copy.delete"
      :description="copy.deleteOwnBody"
      destructive
      :error="deleteFailed ? copy.actionFailed : undefined"
      :open="confirmDelete"
      :title="copy.deleteTitle"
      @cancel="confirmDelete = false"
      @confirm="remove"
    />
    <ConfirmDialog
      :cancel-label="cancelLabel"
      confirm-action="review-load-confirm"
      :confirm-label="copy.loadSaved"
      :description="copy.loadSavedConfirm"
      destructive
      :open="confirmLoad"
      :title="copy.loadSaved"
      @cancel="confirmLoad = false"
      @confirm="loadSaved"
    />
  </form>
</template>
