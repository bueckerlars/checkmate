<script setup lang="ts">
import { Bell, ChevronRight, DoorOpen, Info, KeyRound, LogOut, Palette, Trash2, UserPlus, Users } from '@lucide/vue'
import type { Component } from 'vue'
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
import ChessPiece from '@/components/ChessPiece.vue'
import ChoiceCell from '@/components/ChoiceCell.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api, loadSession, logout } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { locale, t } from '@/lib/i18n'
import { board, boards, pieces, pieceSets } from '@/lib/look'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'
import AdminSettings from './AdminSettings.vue'
import DevicesCard from './DevicesCard.vue'
import InvitesCard from './InvitesCard.vue'
import NotificationsCard from './NotificationsCard.vue'
import PasskeysCard from './PasskeysCard.vue'
import PasswordCard from './PasswordCard.vue'

// A list of sections with the open one next to it. Without the space for both, the list comes first.
type Section = 'profile' | 'appearance' | 'notifications' | 'security' | 'invites' | 'registration' | 'users' | 'about'
interface Item {
  id: Section
  icon: Component
}
const groups = computed<{ title?: string; items: Item[] }[]>(() => [
  {
    items: [
      { id: 'appearance', icon: Palette },
      { id: 'notifications', icon: Bell },
      { id: 'security', icon: KeyRound },
      ...(session.user?.role === 'user' ? [] : [{ id: 'invites' as const, icon: UserPlus }]),
    ],
  },
  ...(session.user?.role === 'admin'
    ? [
        {
          title: t('admin'),
          items: [
            { id: 'registration' as const, icon: DoorOpen },
            { id: 'users' as const, icon: Users },
          ],
        },
      ]
    : []),
  { items: [{ id: 'about', icon: Info }] },
])

const route = useRoute()
const router = useRouter()
const chosen = computed(() => route.params.section as Section | '' | undefined)
const section = computed(() => chosen.value || 'profile')
watch(
  [section, groups],
  () => {
    const known = section.value === 'profile' || groups.value.some((g) => g.items.some((i) => i.id === section.value))
    if (!known) router.replace('/settings')
  },
  { immediate: true },
)

const themeChoice = theme.store
const deleting = ref(false)
const confirmation = ref('')

function askToDelete() {
  confirmation.value = ''
  deleting.value = true
}
const [busy, deleteAccount] = useBusy(async () => {
  await api('DELETE', '/me', { password: confirmation.value })
  await loadSession()
})
</script>

<template>
  <div v-if="session.user" class="grid grid-cols-[minmax(0,1fr)] gap-8 lg:grid-cols-[15rem_minmax(0,1fr)]">
    <div :class="chosen && 'max-lg:hidden'">
      <h1 class="mb-6 text-2xl font-semibold tracking-tight">{{ t('settings') }}</h1>
      <nav :aria-label="t('settings')" class="grid gap-5">
        <RouterLink
          to="/settings/profile"
          class="flex items-center gap-3 rounded-lg border bg-card p-3 outline-none focus-visible:ring-2 focus-visible:ring-ring lg:border-transparent lg:p-2 lg:hover:bg-accent"
          :class="section === 'profile' ? 'lg:bg-accent' : 'lg:bg-transparent'"
          :aria-current="section === 'profile' ? 'page' : undefined"
        >
          <PlayerAvatar :id="session.user.id" :name="session.user.username" />
          <span class="min-w-0 flex-1">
            <span class="block truncate font-medium">{{ session.user.username }}</span>
            <span class="block truncate text-xs text-muted-foreground">{{ t('profile') }}</span>
          </span>
          <ChevronRight class="size-4 shrink-0 text-muted-foreground lg:hidden" />
        </RouterLink>
        <div v-for="(g, i) in groups" :key="i">
          <h2 v-if="g.title" class="mb-1.5 px-3 text-xs font-medium text-muted-foreground lg:px-2">{{ g.title }}</h2>
          <div
            class="divide-y overflow-hidden rounded-lg border bg-card lg:grid lg:gap-0.5 lg:divide-y-0 lg:overflow-visible lg:rounded-none lg:border-0 lg:bg-transparent"
          >
            <RouterLink
              v-for="item in g.items"
              :key="item.id"
              :to="`/settings/${item.id}`"
              class="flex items-center gap-3 px-3 py-3 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset lg:rounded-md lg:px-2 lg:py-2 lg:hover:bg-accent"
              :class="section === item.id && 'font-medium lg:bg-accent'"
              :aria-current="section === item.id ? 'page' : undefined"
            >
              <component :is="item.icon" class="size-4 shrink-0 text-muted-foreground" />
              <span class="min-w-0 flex-1 truncate">{{ t(item.id) }}</span>
              <ChevronRight class="size-4 shrink-0 text-muted-foreground lg:hidden" />
            </RouterLink>
          </div>
        </div>
      </nav>
    </div>

    <section :aria-label="t(section)" class="max-w-2xl min-w-0" :class="!chosen && 'max-lg:hidden'">
      <BackButton to="/settings" class="lg:hidden" />
      <h2 class="mb-6 text-2xl font-semibold tracking-tight lg:text-xl lg:leading-8">{{ t(section) }}</h2>
      <!-- One surface for the whole section. Lines separate its parts. -->
      <div class="divide-y overflow-hidden rounded-lg border bg-card">
        <template v-if="section === 'profile'">
          <div class="flex items-center gap-4 px-4 py-5 sm:px-5">
            <PlayerAvatar :id="session.user.id" :name="session.user.username" class="size-12 text-xl" />
            <div class="min-w-0">
              <p class="font-semibold wrap-break-word">{{ session.user.username }}</p>
              <p class="text-sm text-muted-foreground">{{ t(`role_${session.user.role}`) }}</p>
            </div>
          </div>
          <button type="button" class="settings-action" @click="logout"><LogOut /> {{ t('logout') }}</button>
          <button type="button" class="settings-action text-destructive" @click="askToDelete">
            <Trash2 /> {{ t('deleteAccount') }}
          </button>
        </template>
        <Card v-else-if="section === 'appearance'">
          <CardContent class="grid gap-4">
            <div class="flex items-center justify-between gap-4">
              <Label for="language">{{ t('language') }}</Label>
              <Select v-model="locale">
                <SelectTrigger id="language" class="w-36"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="en">English</SelectItem>
                  <SelectItem value="de">Deutsch</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="flex items-center justify-between gap-4">
              <Label for="theme">{{ t('theme') }}</Label>
              <Select v-model="themeChoice">
                <SelectTrigger id="theme" class="w-36"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="auto">{{ t('system') }}</SelectItem>
                  <SelectItem value="light">{{ t('light') }}</SelectItem>
                  <SelectItem value="dark">{{ t('dark') }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <fieldset>
              <legend class="mb-2 text-sm font-medium">{{ t('boardLook') }}</legend>
              <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
                <ChoiceCell v-for="b in boards" :key="b" v-model="board" name="board" :value="b">
                  <span class="grid w-full gap-1.5 p-2" :data-board="b">
                    <span class="grid grid-cols-2 overflow-hidden rounded-sm">
                      <ChessPiece piece="king" color="black" class="look-square bg-board-light" />
                      <ChessPiece piece="king" color="white" class="look-square bg-board-dark" />
                    </span>
                    {{ t(`board_${b}`) }}
                  </span>
                </ChoiceCell>
              </div>
            </fieldset>
            <fieldset>
              <legend class="mb-2 text-sm font-medium">{{ t('pieceLook') }}</legend>
              <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
                <ChoiceCell v-for="(name, p) in pieceSets" :key="p" v-model="pieces" name="pieces" :value="p">
                  <span class="grid w-full gap-1.5 p-2" :data-pieces="p">
                    <span class="grid grid-cols-3 overflow-hidden rounded-sm">
                      <ChessPiece piece="queen" color="white" class="look-square bg-board-dark" />
                      <ChessPiece piece="knight" color="black" class="look-square bg-board-light" />
                      <ChessPiece piece="pawn" color="white" class="look-square bg-board-dark" />
                    </span>
                    {{ name || t('classicPieces') }}
                  </span>
                </ChoiceCell>
              </div>
            </fieldset>
            <p class="text-sm text-muted-foreground">{{ t('lookDevice') }}</p>
          </CardContent>
        </Card>
        <template v-else-if="section === 'notifications'">
          <NotificationsCard />
        </template>
        <template v-else-if="section === 'security'">
          <PasswordCard />
          <PasskeysCard />
          <DevicesCard />
        </template>
        <InvitesCard v-else-if="section === 'invites'" />
        <AdminSettings
          v-else-if="session.user.role === 'admin' && (section === 'registration' || section === 'users')"
          :section="section"
        />
        <Card v-else-if="section === 'about'">
          <CardContent class="grid gap-4">
            <div class="flex items-center gap-3">
              <img src="/icon.svg" alt="" class="size-12 rounded-lg" />
              <div class="min-w-0">
                <p class="font-medium">checkmate</p>
                <p class="text-sm text-muted-foreground">{{ session.version }}</p>
              </div>
            </div>
            <Button variant="outline" as-child class="justify-self-start"
              ><a href="https://github.com/bueckerlars/checkmate" target="_blank" rel="noreferrer">{{
                t('sourceCode')
              }}</a></Button
            >
          </CardContent>
        </Card>
      </div>
    </section>
  </div>
  <Dialog v-model:open="deleting">
    <DialogContent>
      <form class="grid gap-4" @submit.prevent="deleteAccount">
        <DialogHeader>
          <DialogTitle>{{ t('deleteAccount') }}</DialogTitle>
          <DialogDescription>{{ t('deleteAccountText') }}</DialogDescription>
        </DialogHeader>
        <div class="grid gap-2">
          <Label for="confirmation">{{ t('password') }}</Label>
          <Input id="confirmation" v-model="confirmation" type="password" required autocomplete="current-password" />
        </div>
        <DialogFooter
          ><Button type="submit" variant="destructive" :disabled="busy">{{ t('deleteAccount') }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>

<style scoped>
@reference '../../style.css';
.settings-action {
  @apply flex w-full items-center gap-3 px-4 py-3.5 text-left text-sm font-medium outline-none hover:bg-muted/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset sm:px-5;
}
.look-square {
  @apply aspect-square;
  background-image: var(--board-grain);
  background-size: 400%;
}
.settings-action :deep(svg) {
  @apply size-4;
}
</style>
