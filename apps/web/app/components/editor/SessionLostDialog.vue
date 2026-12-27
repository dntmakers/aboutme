<script setup lang="ts">
import { computed, ref } from 'vue';

import {
  AlertDialog,
  AlertDialogBody,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogIntro,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import OpenSignIn from '@/components/app/OpenSignIn.vue';
import { Button } from '@/components/ui/button';
import { useAccountNoticeCover } from '../../composables/useAccountNotice';
import { useAccountChanged, useAccountNames } from '../../composables/useAuth';
import { useFieldDrafts } from '../../composables/useFieldDrafts';
import type { ResumeEditorActions } from '../../composables/useResumeEditor';
import {
  hasUnsavedEdits,
} from '../../composables/useUnsavedNavigationGuard';
import { editorShellCopy } from '../../i18n/editor-shell';
import { shellCopy } from '../../i18n/shell';
import { signedOutRedirect } from '../../utils/returnPath';
import LocaleToggle from '../app/LocaleToggle.vue';

const props = defineProps<{
  readonly open: boolean;
  readonly actions: ResumeEditorActions;
}>();
const route = useRoute();
const { locale } = useLocale();
const copy = computed(() => editorShellCopy[locale.value]);
const changed = useAccountChanged();
const names = useAccountNames();
useAccountNoticeCover(() => props.open && changed.value);
const drafts = useFieldDrafts();
const clean = computed(() => {
  const record = props.actions.record?.value;
  return record !== undefined
    && !hasUnsavedEdits(record)
    && (drafts?.count.value ?? 0) === 0;
});
const message = computed(() => {
  if (!changed.value) {
    return {
      title: copy.value.sessionLostTitle,
      text: clean.value
        ? copy.value.sessionLostClean
        : copy.value.sessionLostDescription,
    };
  }
  const shell = shellCopy[locale.value];
  return {
    title: shell.accountChangedTitle,
    text: shell.accountChangedHeld(names.value.own, names.value.other),
  };
});
const signIn = ref<{ $el?: HTMLElement } | null>(null);
const choiceClass = 'h-auto min-h-10 whitespace-normal pointer-coarse:min-h-11';

function onOpenAutoFocus(event: Event): void {
  event.preventDefault();
  signIn.value?.$el?.focus();
}

async function discardAndSignIn(): Promise<void> {
  props.actions.discard();
  await navigateTo(signedOutRedirect(route.fullPath));
}
</script>

<template>
  <AlertDialog :open="open">
    <AlertDialogContent
      @escape-key-down.prevent
      @open-auto-focus="onOpenAutoFocus"
    >
      <AlertDialogHeader>
        <AlertDialogTitle>{{ message.title }}</AlertDialogTitle>
      </AlertDialogHeader>
      <AlertDialogBody>
        <AlertDialogIntro>
          <AlertDialogDescription class="[overflow-wrap:anywhere]">
            {{ message.text }}
          </AlertDialogDescription>
          <LocaleToggle
            class="justify-self-center sm:justify-self-start"
            :label="copy.localeLabel"
            @pointerdown.prevent
          />
        </AlertDialogIntro>
      </AlertDialogBody>
      <AlertDialogFooter class="flex-col sm:flex-col">
        <OpenSignIn
          ref="signIn"
          data-action="open-sign-in"
          pill
        />
        <Button
          :class="choiceClass"
          data-action="resume-after-auth"
          variant="outline"
          @click="actions.resumeAfterAuth()"
        >
          {{ copy.resumeAfterSignIn }}
        </Button>
        <Button
          v-if="!clean || changed"
          :class="choiceClass"
          data-action="discard-and-sign-in"
          variant="destructive"
          @click="discardAndSignIn"
        >
          {{ copy.discardAndSignIn }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
