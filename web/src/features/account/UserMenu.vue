<script setup lang="ts">
import { ChevronsUpDown, LogOut, Moon, Settings } from '@lucide/vue'
import { RouterLink, useRoute } from 'vue-router'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { logout } from '@/lib/api'
import { t } from '@/lib/i18n'
import { setDark, theme } from '@/lib/theme'
import type { User } from '@/lib/types'

/** At the bottom of the sidebar, or as a `tab` of the bottom bar on phones. */
defineProps<{ user: User; tab?: boolean }>()
const route = useRoute()
</script>

<template>
  <DropdownMenu>
    <DropdownMenuTrigger
      :aria-label="`${user.username}: ${t('userMenu')}`"
      class="flex items-center text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
      :class="[
        tab
          ? 'min-w-0 flex-1 flex-col gap-0.5 px-1 py-2 text-xs focus-visible:ring-inset'
          : 'w-full min-w-0 gap-3 rounded-lg p-2 text-left hover:bg-sidebar-accent data-[state=open]:bg-sidebar-accent md:max-lg:justify-center',
        route.path.startsWith('/settings')
          ? tab
            ? 'font-semibold'
            : 'bg-sidebar-accent'
          : tab && 'text-sidebar-foreground/75',
      ]"
    >
      <span v-if="tab" class="rounded-md px-4 py-1" :class="route.path.startsWith('/settings') && 'bg-sidebar-accent'"
        ><PlayerAvatar :id="user.id" :name="user.username" class="size-5.5! rounded-sm text-xs"
      /></span>
      <PlayerAvatar v-else :id="user.id" :name="user.username" />
      <span v-if="tab" class="max-w-full truncate">{{ t('account') }}</span>
      <span v-else class="min-w-0 flex-1 overflow-hidden md:max-lg:hidden">
        <span class="block truncate font-medium">{{ user.username }}</span>
        <span class="block text-sidebar-foreground/75 tabular-nums">{{ user.rating }}</span>
      </span>
      <ChevronsUpDown v-if="!tab" class="size-4 shrink-0 text-sidebar-foreground/75 md:max-lg:hidden" />
    </DropdownMenuTrigger>
    <DropdownMenuContent
      side="top"
      :collision-padding="8"
      :align="tab ? 'end' : 'start'"
      :class="tab ? 'w-56' : 'w-54'"
    >
      <DropdownMenuItem as-child
        ><RouterLink to="/settings"><Settings /> {{ t('settings') }}</RouterLink></DropdownMenuItem
      >
      <!-- Stays open, so that the change can be seen and taken back. -->
      <DropdownMenuCheckboxItem
        :model-value="theme === 'dark'"
        class="group/theme pr-1.5"
        @update:model-value="setDark(!!$event)"
        @select.prevent
      >
        <template #indicator-icon><span /></template>
        <Moon /> {{ t('darkMode') }}
        <span
          aria-hidden="true"
          class="ml-auto flex h-4.5 w-8 items-center rounded-full bg-input p-px transition-colors group-data-[state=checked]/theme:bg-info"
          ><span
            class="size-4 rounded-full bg-background transition-transform group-data-[state=checked]/theme:translate-x-3.5"
        /></span>
      </DropdownMenuCheckboxItem>
      <DropdownMenuSeparator />
      <DropdownMenuItem @select="logout"><LogOut /> {{ t('logout') }}</DropdownMenuItem>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
