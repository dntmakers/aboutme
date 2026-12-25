<script setup lang="ts">
defineProps<{
  readonly heading: string;
  readonly links: readonly { readonly to: string; readonly title: string }[];
  readonly allLabel: string;
  readonly allTo: string;
}>();

const linkClass = 'inline-flex items-center underline-offset-4 wrap-anywhere '
  + 'hover:underline focus-visible:underline pointer-coarse:min-h-11';
</script>

<template>
  <section
    :aria-labelledby="links.length > 0 ? 'knowledge-more-heading' : undefined"
    data-testid="knowledge-more"
  >
    <template v-if="links.length > 0">
      <h2
        id="knowledge-more-heading"
        class="text-lg font-bold"
      >
        {{ heading }}
      </h2>
      <ul class="mt-3 mb-4 grid gap-2">
        <li
          v-for="link in links"
          :key="link.to"
        >
          <NuxtLink
            :class="[linkClass, 'text-md font-semibold']"
            :to="link.to"
          >{{ link.title }}</NuxtLink>
        </li>
      </ul>
    </template>
    <NuxtLink
      :class="[linkClass, 'text-sm font-semibold']"
      :to="allTo"
    >{{ allLabel }}</NuxtLink>
  </section>
</template>
