<script setup lang="ts">
import { Trash2 } from '@lucide/vue';
import { computed } from 'vue';

import FormField from '@/components/app/FormField.vue';
import IconButton from '@/components/app/IconButton.vue';
import { Badge } from '@/components/ui/badge';
import {
  NativeSelect,
  NativeSelectOption,
} from '@/components/ui/native-select';
import { Textarea } from '@/components/ui/textarea';
import type { Locale } from '../../i18n/locale';
import { sharedReviewCopy } from '../../i18n/shared-review';
import { goneLabel, type PartOption } from '../../shared-review/anchors';
import {
  bodyField,
  type DraftComment,
  type FieldErrors,
  partField,
  resolvedChanged,
} from '../../shared-review/draft';
import { COMMENT_LIMIT } from '../../shared-review/textRules';
import { counterText, errorText, fieldId } from './fieldText';

const props = defineProps<{
  readonly comment: DraftComment;
  readonly number: number;
  readonly options: readonly PartOption[];
  readonly errors: FieldErrors;
  readonly locale: Locale;
}>();
const emit = defineEmits<{
  'update:part': [value: string];
  'update:body': [value: string];
  'remove': [];
}>();

const copy = computed(() => sharedReviewCopy[props.locale]);
const gone = computed(() => {
  const { part, sectionType } = props.comment;
  if (part === '' || sectionType === undefined) return null;
  return props.options.some((option) => option.value === part)
    ? null
    : { value: part, label: goneLabel(sectionType, props.locale) };
});
const partError = computed(
  () => errorText(copy.value, props.errors[partField(props.comment.key)]),
);
const bodyError = computed(
  () => errorText(copy.value, props.errors[bodyField(props.comment.key)]),
);

function onPart(event: Event): void {
  emit('update:part', (event.target as HTMLSelectElement).value);
}
</script>

<template>
  <fieldset
    class="grid gap-3 rounded-[var(--radius)] border border-border p-4"
    :data-comment="comment.key"
  >
    <legend class="sr-only">
      {{ copy.commentLabel(number) }}
    </legend>
    <div class="flex items-center justify-between gap-2">
      <span class="flex items-center gap-2 text-sm font-semibold">
        <span aria-hidden="true">{{ number }}</span>
        <Badge
          v-if="comment.original?.resolved"
          data-resolved
          variant="outline"
        >{{ copy.resolved }}</Badge>
      </span>
      <IconButton
        class="size-9 pointer-coarse:size-11"
        data-action="review-remove-comment"
        :label="copy.removeComment(number)"
        @click="emit('remove')"
      >
        <Trash2 aria-hidden="true" />
      </IconButton>
    </div>
    <FormField
      :id="fieldId(partField(comment.key))"
      v-slot="{ id, describedBy, invalid }"
      :error="partError"
      :label="copy.part"
      name="part"
    >
      <NativeSelect
        :id="id"
        :aria-describedby="describedBy"
        :aria-invalid="invalid"
        class="max-w-full"
        data-review-part
        :model-value="comment.part"
        @change="onPart"
      >
        <NativeSelectOption
          disabled
          value=""
        >
          {{ copy.partChoose }}
        </NativeSelectOption>
        <NativeSelectOption
          v-if="gone !== null"
          :value="gone.value"
        >
          {{ gone.label }}
        </NativeSelectOption>
        <NativeSelectOption
          v-for="option in options"
          :key="option.value"
          :value="option.value"
        >
          {{ option.label }}
        </NativeSelectOption>
      </NativeSelect>
    </FormField>
    <FormField
      :id="fieldId(bodyField(comment.key))"
      v-slot="{ id, describedBy, invalid }"
      :error="bodyError"
      :hint="counterText(comment.body, COMMENT_LIMIT)"
      :label="copy.comment"
      name="body"
    >
      <Textarea
        :id="id"
        :aria-describedby="describedBy"
        :aria-invalid="invalid"
        data-review-body
        :model-value="comment.body"
        :rows="3"
        @update:model-value="(value) => emit('update:body', String(value))"
      />
    </FormField>
    <p
      v-if="resolvedChanged(comment)"
      class="text-xs text-muted-foreground"
      data-resolved-hint
    >
      {{ copy.resolvedHint }}
    </p>
  </fieldset>
</template>

<style scoped>
:deep([data-slot="native-select-wrapper"]) {
  width: 100%;
}
</style>
