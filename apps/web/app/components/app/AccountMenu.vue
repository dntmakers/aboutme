<script setup lang="ts">
import { LogOut } from '@lucide/vue';
import { computed } from 'vue';
import { DropdownMenuItem } from '@/components/ui/dropdown-menu';
import { shellCopy } from '@/i18n/shell';
import HeaderMenu from './HeaderMenu.vue';

const { logout } = useAuth();
const locale = useRouteLocale();
const copy = computed(() => shellCopy[locale.value]);

function signOut(): void {
  void logout();
}
</script>

<template>
  <HeaderMenu>
    <DropdownMenuItem
      data-testid="account-menu-logout"
      @select="signOut"
    >
      <LogOut aria-hidden="true" />{{ copy.logout }}
    </DropdownMenuItem>
  </HeaderMenu>
</template>
