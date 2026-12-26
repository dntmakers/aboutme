<script setup lang="ts">
import { computed, ref } from 'vue';

import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Button, buttonVariants } from '@/components/ui/button';
import { cn } from '@/lib/utils';
import { useAccountNoticeCover } from '../../composables/useAccountNotice';
import { useAccountChanged, useAccountNames } from '../../composables/useAuth';
import type { ResumeEditorActions } from '../../composables/useResumeEditor';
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
const message = computed(() => {
  if (!changed.value) {
    return {
      title: copy.value.sessionLostTitle,
      text: copy.value.sessionLostDescription,
    };
  }
  const shell = shellCopy[locale.value];
  return {
    title: shell.accountChangedTitle,
    text: shell.accountChangedHeld(names.value.own, names.value.other),
  };
});
const signIn = ref<HTMLElement | null>(null);
const choiceClass = 'h-auto min-h-10 whitespace-normal pointer-coarse:min-h-11';

function onOpenAutoFocus(event: Event): void {
  event.preventDefault();
  signIn.value?.focus();
}

async function discardAndSignIn(): Promise<void> {
  props.actions.discard();
  await navigateTo(signedOutRedirect(route.fullPath));
}
</script>

<template>
  <AlertDialog :open="open">
    <AlertDialogContent
      class="max-h-[calc(100dvh-2rem)] grid-cols-[minmax(0,1fr)]
        overflow-y-auto"
      @escape-key-down.prevent
      @open-auto-focus="onOpenAutoFocus"
    >
      <AlertDialogHeader>
        <AlertDialogTitle>{{ message.title }}</AlertDialogTitle>
        <AlertDialogDescription class="[overflow-wrap:anywhere]">
          {{ message.text }}
        </AlertDialogDescription>
        <LocaleToggle
          class="w-fit self-center sm:self-start"
          :label="copy.localeLabel"
          @pointerdown.prevent
        />
      </AlertDialogHeader>
      <AlertDialogFooter class="flex-col sm:flex-col">
        <a
          ref="signIn"
          :class="cn(buttonVariants(), choiceClass)"
          data-action="open-sign-in"
          href="/login"
          target="_blank"
          rel="noopener noreferrer"
        >
          {{ copy.openSignIn }}
        </a>
        <Button
          :class="choiceClass"
          data-action="resume-after-auth"
          variant="outline"
          @click="actions.resumeAfterAuth()"
        >
          {{ copy.resumeAfterSignIn }}
        </Button>
        <Button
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
