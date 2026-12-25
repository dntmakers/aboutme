<script setup lang="ts">
import { Button } from '@/components/ui/button';
import {
  localeNames,
  type Locale,
  localeShortNames,
  locales,
} from '@/i18n/locale';
import { cn } from '@/lib/utils';

withDefaults(defineProps<{
  readonly label: string;
  readonly testId?: 'landing-locale' | 'workspace-locale';
  readonly compact?: boolean;
  readonly current?: Locale;
  readonly links?: Readonly<Record<Locale, string>>;
}>(), {
  testId: undefined,
  compact: false,
  current: undefined,
  links: undefined,
});

const { locale, setLocale } = useLocale();
const NuxtLink = resolveComponent('NuxtLink');

const localeClass = cn(
  'h-[30px] rounded-full px-2 text-[13px] font-semibold',
  'text-muted-foreground aria-[pressed=false]:hover:text-foreground',
  'hover:no-underline focus-visible:no-underline',
  'aria-pressed:bg-foreground aria-pressed:text-background',
  'aria-[current=page]:bg-foreground aria-[current=page]:text-background',
);
</script>

<template>
  <div
    class="flex w-fit items-center gap-0.5 rounded-full bg-surface-mist p-[3px]"
    role="group"
    :aria-label="label"
    :data-testid="testId"
  >
    <template
      v-for="option in locales"
      :key="option"
    >
      <Button
        as-child
        :class="localeClass"
        size="sm"
        variant="link"
      >
        <component
          :is="links === undefined ? 'button' : NuxtLink"
          :aria-current="links !== undefined && current === option
            ? 'page'
            : undefined"
          :aria-label="localeNames[option]"
          :aria-pressed="links === undefined ? locale === option : undefined"
          :data-testid="testId === undefined
            ? undefined
            : `${testId}-${option}`"
          :hreflang="links === undefined ? undefined : option"
          :lang="option"
          :to="links?.[option]"
          :type="links === undefined ? 'button' : undefined"
          @click="setLocale(option)"
        >
          <span
            aria-hidden="true"
            :class="compact ? 'lg:hidden' : 'sm:hidden'"
          >{{ localeShortNames[option] }}</span>
          <span
            aria-hidden="true"
            :class="compact ? 'hidden lg:inline' : 'hidden sm:inline'"
          >{{ localeNames[option] }}</span>
        </component>
      </Button>
    </template>
  </div>
</template>
