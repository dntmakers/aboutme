<script setup lang="ts">
import type { components } from '@/api/generated/openapi';
import StateMark from '@/components/app/StateMark.vue';
import type { ViewsIndexCopy } from '@/i18n/views';

type ViewSummary = components['schemas']['ViewSummary'];

const props = defineProps<{
  readonly resume: ViewSummary;
  readonly copy: ViewsIndexCopy;
}>();
</script>

<template>
  <li
    class="relative flex min-h-48 flex-col rounded-[var(--radius-card)]
      border border-border bg-card transition-transform duration-200
      ease-out hover:-translate-y-1 motion-reduce:transition-none
      motion-reduce:hover:translate-y-0"
    :data-testid="`views-resume-${props.resume.id}`"
  >
    <NuxtLink
      class="block p-6 pb-3 after:absolute after:inset-0"
      :to="`/app/views/${props.resume.id}`"
    >
      <span class="block truncate pr-4 text-lg font-semibold">
        {{ props.resume.title }}
      </span>
      <dl
        class="mt-3 grid grid-cols-1 gap-3 text-sm sm:grid-cols-3
          md:grid-cols-1"
      >
        <div>
          <dt class="text-xs text-muted-foreground">
            {{ props.copy.last7 }}
          </dt>
          <dd class="tabular-nums">
            <span class="block">{{
              props.copy.real(props.resume.last7.real)
            }}</span>
            <span class="block text-muted-foreground">{{
              props.copy.notCounted(props.resume.last7.filtered)
            }}</span>
          </dd>
        </div>
        <div>
          <dt class="text-xs text-muted-foreground">
            {{ props.copy.last30 }}
          </dt>
          <dd class="tabular-nums">
            <span class="block">{{
              props.copy.real(props.resume.last30.real)
            }}</span>
            <span class="block text-muted-foreground">{{
              props.copy.notCounted(props.resume.last30.filtered)
            }}</span>
          </dd>
        </div>
        <div>
          <dt class="text-xs text-muted-foreground">
            {{ props.copy.last90 }}
          </dt>
          <dd class="tabular-nums">
            <span class="block">{{
              props.copy.real(props.resume.last90.real)
            }}</span>
            <span class="block text-muted-foreground">{{
              props.copy.notCounted(props.resume.last90.filtered)
            }}</span>
          </dd>
        </div>
      </dl>
    </NuxtLink>
    <span
      class="relative z-10 mt-auto block px-6 pt-8 pb-5"
      :class="{
        'pointer-events-none': !props.resume.live || !props.resume.slug,
      }"
    >
      <StateMark
        v-if="props.resume.live && props.resume.slug"
        state="public"
        :link="`/${props.resume.slug}`"
        wrap
      />
      <StateMark
        v-else
        state="draft"
      />
    </span>
  </li>
</template>
