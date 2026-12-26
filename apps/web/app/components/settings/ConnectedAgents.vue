<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue';
import ConfirmDialog from '../app/ConfirmDialog.vue';
import EmptyState from '../app/EmptyState.vue';
import LoadingState from '../app/LoadingState.vue';
import StatusBanner from '../app/StatusBanner.vue';
import LocaleToggle from '../app/LocaleToggle.vue';
import { Badge } from '../ui/badge';
import { Button } from '../ui/button';
import {
  type AgentGrant,
  AgentGrantsFailure,
  useAgentGrants,
} from '../../composables/agentGrants';
import { useAccountChanged, useAuth } from '../../composables/useAuth';
import { useCapabilities } from '../../composables/useCapabilities';
import { agentSettingsCopy } from '../../i18n/agent-settings';
import { signedOutRedirect } from '../../utils/returnPath';

const SIGN_IN = signedOutRedirect('/app/settings/sessions');

const { grants, refresh, revoke } = useAgentGrants();
const { csrfToken } = useAuth();
const { changeReview } = useCapabilities();

const accountChanged = useAccountChanged();
const loading = ref(true);
const unavailable = ref(false);
const selected = ref<AgentGrant | null>(null);
const withdrawing = ref(false);
const revokePending = ref(false);
const actionFailed = ref(false);
const heading = ref<HTMLElement | null>(null);
const { locale } = useLocale();
const copy = computed(() => agentSettingsCopy[locale.value]);
const selectedName = computed(() => selected.value?.clientName ?? '');
const dialog = computed(() => withdrawing.value
  ? {
      title: copy.value.withdrawTitle,
      description: copy.value.withdrawDescription(selectedName.value),
      confirm: copy.value.withdraw,
    }
  : {
      title: copy.value.revokeTitle,
      description: changeReview.value
        ? copy.value.revokeDescriptionReview(selectedName.value)
        : copy.value.revokeDescription(selectedName.value),
      confirm: copy.value.revokeConfirm,
    });

function formatTime(value: string): string {
  return new Intl.DateTimeFormat(locale.value === 'vi' ? 'vi-VN' : 'en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  }).format(new Date(value));
}

function failureKind(error: unknown): AgentGrantsFailure | null {
  return error instanceof AgentGrantsFailure ? error : null;
}

let loaded = false;

async function load(): Promise<void> {
  loading.value = true;
  unavailable.value = false;
  try {
    await refresh();
    loaded = true;
  } catch (error) {
    const kind = failureKind(error)?.kind;
    if (kind === 'account-changed') {
      if (loaded) loading.value = false;
      return;
    }
    if (kind === 'session-required') await navigateTo(SIGN_IN);
    else unavailable.value = true;
  }
  loading.value = false;
}

onMounted(() => {
  void load();
});
watch(accountChanged, (changed) => {
  if (!changed && loading.value) void load();
});

function openConfirmation(grant: AgentGrant): void {
  withdrawing.value = !grant.connected;
  actionFailed.value = false;
  selected.value = grant;
}

function closeConfirmation(): void {
  if (revokePending.value) return;
  closeAfterAction();
}

async function confirmRevoke(): Promise<void> {
  if (revokePending.value || selected.value === null) return;
  revokePending.value = true;
  actionFailed.value = false;
  const grant = selected.value;
  try {
    await revoke(grant.id);
    closeAfterAction();
    await refreshAfterAction();
    await focusHeadingWithout(grant.id);
  } catch (error) {
    const failure = failureKind(error);
    if (failure?.kind === 'account-changed') return;
    if (failure?.kind === 'session-required') {
      closeAfterAction();
      await navigateTo(SIGN_IN);
      return;
    }
    if (failure?.kind === 'not-found') {
      closeAfterAction();
      await refreshAfterAction();
      await focusHeadingWithout(grant.id);
      return;
    }
    actionFailed.value = true;
  } finally {
    revokePending.value = false;
  }
}

function closeAfterAction(): void {
  selected.value = null;
}

async function focusHeadingWithout(id: string): Promise<void> {
  if (grants.value.some((grant) => grant.id === id)) return;
  await nextTick();
  heading.value?.focus();
}

async function refreshAfterAction(): Promise<void> {
  try {
    await refresh();
    unavailable.value = false;
  } catch (error) {
    const kind = failureKind(error)?.kind;
    if (kind === 'account-changed') return;
    if (kind === 'session-required') {
      await navigateTo(SIGN_IN);
      return;
    }
    unavailable.value = true;
  }
}
</script>

<template>
  <div
    data-testid="connected-agents"
    class="grid gap-4"
  >
    <h2
      id="agents-title"
      ref="heading"
      class="text-lg font-bold"
      tabindex="-1"
    >
      {{ copy.title }}
    </h2>
    <LoadingState
      v-if="loading"
      :label="copy.loading"
      testid="agents-loading"
    />

    <template v-else>
      <template v-if="unavailable">
        <StatusBanner
          kind="error"
          testid="agents-error"
        >
          {{ copy.unavailable }}
        </StatusBanner>
        <Button
          data-testid="agents-retry"
          type="button"
          variant="outline"
          @click="load"
        >
          {{ copy.retry }}
        </Button>
      </template>

      <EmptyState
        v-if="!unavailable && grants.length === 0"
        :title="copy.emptyTitle"
        :description="copy.emptyDescription"
      >
        <template #action>
          <NuxtLink
            class="text-link underline-offset-4 hover:underline"
            data-testid="agents-guide-link"
            to="/guide/mcp"
          >{{ copy.guideLink }}</NuxtLink>
        </template>
      </EmptyState>

      <div
        v-if="grants.length > 0"
        class="grid gap-3"
      >
        <div
          v-for="grant in grants"
          :key="grant.id"
          data-testid="agent-row"
          class="grid justify-items-start gap-3 border-b py-4
            last:border-b-0"
        >
          <h3 class="font-semibold [overflow-wrap:anywhere]">
            <bdi>{{ grant.clientName }}</bdi>
            <template
              v-if="grant.clientKind === 'cimd' && grant.clientHost !== null"
            >
              <bdi
                dir="ltr"
                data-testid="agent-client-host"
              >{{ copy.clientHost(grant.clientHost) }}</bdi>
            </template>
          </h3>
          <div
            v-if="!grant.connected"
            class="text-sm"
          >
            <p data-testid="agent-disconnected">
              {{ copy.disconnected }}
            </p>
            <p
              class="text-muted-foreground"
              data-testid="agent-look-first"
            >
              {{ copy.lookFirst.before }}<NuxtLink
                class="text-link underline underline-offset-4"
                to="/app/resumes"
              >{{ copy.lookFirst.resumes }}</NuxtLink>{{
                copy.lookFirst.between
              }}<NuxtLink
                class="text-link underline underline-offset-4"
                to="/app/projects"
              >{{ copy.lookFirst.projects }}</NuxtLink>{{
                copy.lookFirst.after
              }}
            </p>
          </div>
          <div class="flex flex-wrap gap-2">
            <Badge
              v-for="scope in grant.scopes"
              :key="scope"
              variant="secondary"
            >
              {{ copy.scopes[scope] }}
            </Badge>
          </div>
          <p class="text-muted-foreground text-sm">
            {{ copy.created }}
            <time :datetime="grant.createdAt">{{
              formatTime(grant.createdAt)
            }}</time>
          </p>
          <p class="text-muted-foreground text-sm">
            <time
              v-if="grant.lastUsedAt !== null"
              :datetime="grant.lastUsedAt"
            >{{ copy.lastUsed }} {{ formatTime(grant.lastUsedAt) }}</time>
            <span v-else>{{ copy.neverUsed }}</span>
          </p>
          <Button
            :aria-label="grant.connected
              ? copy.revokeName(grant.clientName)
              : copy.withdrawName(grant.clientName)"
            data-testid="agent-revoke"
            :disabled="!csrfToken || revokePending"
            type="button"
            variant="destructive"
            @click="openConfirmation(grant)"
          >
            {{ grant.connected ? copy.revoke : copy.withdraw }}
          </Button>
        </div>
      </div>

      <NuxtLink
        v-if="grants.length > 0"
        class="text-link underline-offset-4 hover:underline"
        data-testid="agents-guide-link"
        to="/guide/mcp"
      >{{ copy.guideLink }}</NuxtLink>
    </template>

    <ConfirmDialog
      :open="selected !== null"
      :title="dialog.title"
      :description="dialog.description"
      :confirm-label="dialog.confirm"
      :cancel-label="copy.cancel"
      class="[overflow-wrap:anywhere]"
      destructive
      :error="actionFailed ? copy.actionFailed : undefined"
      :busy="revokePending"
      confirm-action="agent-revoke-confirm"
      cancel-action="agent-revoke-cancel"
      @confirm="confirmRevoke"
      @cancel="closeConfirmation"
    >
      <template #header-actions>
        <LocaleToggle
          :label="copy.localeLabel"
          @pointerdown.prevent
        />
      </template>
    </ConfirmDialog>
  </div>
</template>
