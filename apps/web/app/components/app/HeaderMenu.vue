<script setup lang="ts">
import {
  BookOpen, ChartColumn, FilePlus, FileText, FolderKanban, LayoutTemplate,
  ListChecks, LogIn, Menu, MessageSquareText, Moon, NotebookPen, Settings2,
  Sun, UserRound, Users,
} from '@lucide/vue';
import { computed, ref } from 'vue';
import IconButton from '@/components/app/IconButton.vue';
import { useCapabilities } from '@/composables/useCapabilities';
import { shellCopy } from '@/i18n/shell';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { knowledgeIndexPath } from '../../knowledge/paths';

defineOptions({ inheritAttrs: false });
const props = defineProps<{
  readonly signedOut?: boolean;
  readonly accountLinks?: {
    readonly create: string;
    readonly createLabel: string;
    readonly signIn: string;
  };
}>();
const route = useRoute();
const { theme, toggleTheme } = useTheme();
const locale = useRouteLocale();
const copy = computed(() => shellCopy[locale.value]);
const servesTracks = props.signedOut
  ? ref(false)
  : useCapabilities().tracks;
const themeLabel = computed(() =>
  theme.value === 'dark' ? copy.value.lightTheme : copy.value.darkTheme,
);
interface Place {
  readonly id: string;
  readonly label: string;
  readonly icon: typeof Menu;
  readonly to: string;
  readonly root: string;
  readonly phoneOnly: boolean;
}

function place(
  id: string,
  label: string,
  icon: typeof Menu,
  to: string,
  options: Partial<Pick<Place, 'root' | 'phoneOnly'>> = {},
): Place {
  return { id, label, icon, to, root: to, phoneOnly: false, ...options };
}

function accountPlaces(): readonly Place[] {
  const links = props.accountLinks;
  return links === undefined
    ? []
    : [
        place('create', links.createLabel, FilePlus, links.create,
          { root: '/register' }),
        place('sign-in', copy.value.signIn, LogIn, links.signIn,
          { root: '/login' }),
      ];
}

const firstPlaces = computed(() => {
  const text = copy.value;
  return props.signedOut
    ? accountPlaces()
    : [
        place('resumes', text.resumes, FileText, '/app/resumes'),
        place('projects', text.projects, FolderKanban, '/app/projects'),
        ...(servesTracks.value
          ? [place('tracks', text.tracks, NotebookPen, '/app/tracks')]
          : []),
        place('skills', text.skills, ListChecks, '/app/skills'),
        place('views', text.views, ChartColumn, '/app/views'),
        place('reviews', text.feedback, MessageSquareText, '/app/reviews'),
      ];
});
const publicPlaces = computed(() => {
  const text = copy.value;
  const phoneOnly = !props.signedOut;
  return [
    place('templates', text.templates, LayoutTemplate, '/templates',
      { phoneOnly }),
    place('showcase', text.community, Users, '/showcase', { phoneOnly }),
    place('guides', text.guide, BookOpen, knowledgeIndexPath(locale.value),
      { root: '/guide' }),
  ];
});
const groups = computed(() =>
  [firstPlaces.value, publicPlaces.value].filter((group) => group.length > 0));
const currentClass = 'aria-[current=page]:bg-accent '
  + 'aria-[current=page]:font-bold '
  + 'aria-[current=page]:text-accent-foreground';

function current(root: string): 'page' | undefined {
  return route.path === root || route.path.startsWith(`${root}/`)
    ? 'page'
    : undefined;
}
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger as-child>
      <IconButton
        v-bind="$attrs"
        class="relative pointer-coarse:after:absolute
          pointer-coarse:after:-inset-1"
        :data-testid="signedOut ? 'site-menu' : 'account-menu'"
        :label="signedOut ? copy.menu : copy.accountMenu"
      >
        <Menu
          aria-hidden="true"
          class="md:hidden"
        />
        <UserRound
          aria-hidden="true"
          class="max-md:hidden"
        />
      </IconButton>
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end">
      <template
        v-for="(group, index) in groups"
        :key="index"
      >
        <DropdownMenuSeparator
          v-if="index > 0"
          :class="!signedOut && 'sm:hidden'"
        />
        <DropdownMenuItem
          v-for="item in group"
          :key="item.id"
          :aria-current="current(item.root)"
          :class="[currentClass, item.phoneOnly && 'sm:hidden']"
          :data-testid="`account-menu-${item.id}`"
          @select="navigateTo(item.to)"
        >
          <component
            :is="item.icon"
            aria-hidden="true"
          />{{ item.label }}
        </DropdownMenuItem>
      </template>
      <DropdownMenuSeparator />
      <DropdownMenuItem
        v-if="!signedOut"
        :aria-current="current('/app/settings')"
        :class="currentClass"
        data-testid="account-menu-settings"
        @select="navigateTo('/app/settings/sessions')"
      >
        <Settings2 aria-hidden="true" />{{ copy.settings }}
      </DropdownMenuItem>
      <DropdownMenuItem
        data-testid="theme-toggle"
        @select="toggleTheme"
      >
        <Sun
          v-if="theme === 'dark'"
          aria-hidden="true"
        />
        <Moon
          v-else
          aria-hidden="true"
        />
        {{ themeLabel }}
      </DropdownMenuItem>
      <slot />
    </DropdownMenuContent>
  </DropdownMenu>
</template>
