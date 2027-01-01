<script setup lang="ts">
import { ChessKnight, History, Users } from '@lucide/vue'
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { RouterLink, RouterView, useRoute, useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { Toaster } from '@/components/ui/sonner'
import UserMenu from '@/features/account/UserMenu.vue'
import { api } from '@/lib/api'
import { myTurn } from '@/lib/chess'
import { locale, t } from '@/lib/i18n'
import { followChanges, lobby, openGame, startedGame } from '@/lib/live'
import { pushOn, syncPush } from '@/lib/push'
import { session } from '@/lib/session'
import { theme } from '@/lib/theme'
import type { User } from '@/lib/types'

const route = useRoute()
const router = useRouter()

/** What waits for me. */
const waiting = computed(() => {
  const { games = [], challenges = [], friends = [] } = lobby.value ?? {}
  return {
    play: games.filter(myTurn).length + challenges.filter((c) => c.to === session.user?.id).length,
    friends: friends.filter((f) => f.state === 'incoming').length,
  }
})
const links = computed(() => [
  {
    to: '/',
    icon: ChessKnight,
    label: t('play'),
    active: /^\/($|games\/new)/.test(route.path),
    count: waiting.value.play,
  },
  { to: '/games', icon: History, label: t('games'), active: route.path === '/games', count: 0 },
  {
    to: '/friends',
    icon: Users,
    label: t('friends'),
    active: /^\/(friends|users)/.test(route.path),
    count: waiting.value.friends,
  },
])

followChanges()

// A game with a time limit does not wait long for the first move. Only another running game matters more.
watch(startedGame, (id) => {
  const path = `/games/${id}`
  if (route.path === path) return
  // Going back should not lead to the settings of a game that has started.
  if (route.path.startsWith('/games/new')) return router.replace(path)
  if (!lobby.value?.games.some((g) => g.id === openGame.value)) return router.push(path)
  toast(t('gameStarted'), { action: { label: t('openGame'), onClick: () => router.push(path) }, duration: 30_000 })
})

/** Changes with the page, but not between the sections of the settings. Empty until the first page is known. */
const page = computed(() =>
  route.matched.length ? (route.path.startsWith('/settings') ? '/settings' : route.path) : '',
)

const main = useTemplateRef('main')

// Screen readers stay on the old control unless the new heading takes focus.
let focusWait: MutationObserver | undefined
watch(page, async (_, before) => {
  focusWait?.disconnect()
  if (!before) return // the browser starts at the top on its own
  await nextTick()
  const content = main.value
  if (!content) return
  /** False while the heading is not there, because the page is still loading. */
  const place = () => {
    // Someone was faster and is already in the page or in a dialog.
    if (content.contains(document.activeElement) || document.querySelector('[role="dialog"], [role="alertdialog"]'))
      return true
    const heading = content.querySelector('h1')
    if (!heading) return false
    heading.tabIndex = -1
    heading.classList.add('outline-none')
    heading.focus({ preventScroll: true })
    return true
  }
  if (place()) return
  focusWait = new MutationObserver(() => {
    if (place()) focusWait?.disconnect()
  })
  focusWait.observe(content, { childList: true, subtree: true })
})

// Only the new page fades: the old one would stay for a moment and take taps that are meant for the new one.
watch(
  page,
  (_, before) => {
    if (before && !matchMedia('(prefers-reduced-motion: reduce)').matches)
      main.value?.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 140, easing: 'ease' })
  },
  { flush: 'post' },
)

// The sidebar shows my rating, which changes when a rated game ends.
watch(
  () => lobby.value?.games.length,
  async (_, before) => {
    if (before === undefined) return
    const { user } = await api<{ user: User | null }>('GET', '/status')
    if (user && user.id === session.user?.id) session.user.rating = user.rating
  },
)

watch([() => session.user?.id, pushOn, locale], syncPush, { immediate: true })

// Session ended elsewhere, for example by a password change.
watch(
  () => session.user,
  (user) => {
    if (!user && !route.meta.public) router.push({ path: '/login', query: { next: route.fullPath } })
  },
)
// Someone else logged in from another tab: nothing of the first person may stay on the screen.
watch(
  () => session.user?.id,
  (id, old) => {
    if (id && old) location.reload()
  },
)
</script>

<template>
  <div v-if="session.user && !route.meta.public && !route.meta.bare" class="min-h-dvh md:pl-18 lg:pl-60">
    <aside class="fixed inset-y-0 left-0 hidden w-18 flex-col bg-sidebar p-3 text-sidebar-foreground md:flex lg:w-60">
      <RouterLink
        to="/"
        class="mb-5 flex items-center gap-3 rounded-lg p-2 text-lg font-semibold tracking-tight outline-none focus-visible:ring-2 focus-visible:ring-ring"
      >
        <img src="/icon.svg" alt="" class="size-8 rounded-md" />
        <span class="md:max-lg:sr-only">checkmate</span>
      </RouterLink>
      <nav class="flex flex-col gap-1">
        <RouterLink
          v-for="link in links"
          :key="link.to"
          :to="link.to"
          class="relative flex h-11 items-center gap-3 rounded-lg px-3 text-[15px] outline-none hover:bg-sidebar-accent focus-visible:ring-2 focus-visible:ring-ring md:max-lg:h-12 md:max-lg:justify-center"
          :class="
            link.active ? 'bg-sidebar-accent font-semibold' : 'text-sidebar-foreground/75 hover:text-sidebar-foreground'
          "
          :title="link.label"
          :aria-current="link.active ? 'page' : undefined"
        >
          <component :is="link.icon" class="size-5" />
          <span class="md:max-lg:sr-only">{{ link.label }}</span>
          <span
            v-if="link.count"
            class="ml-auto min-w-5 rounded-full bg-primary px-1.5 text-center text-xs leading-5 font-semibold text-primary-foreground tabular-nums md:max-lg:absolute md:max-lg:top-1 md:max-lg:right-1"
            >{{ link.count }}</span
          >
        </RouterLink>
      </nav>
      <div class="mt-auto min-w-0">
        <UserMenu :user="session.user" />
      </div>
    </aside>

    <main
      ref="main"
      class="mx-auto px-4 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[calc(5.5rem+env(safe-area-inset-bottom))] md:px-8 md:py-8"
      :class="route.path.startsWith('/games/') ? 'max-w-7xl' : 'max-w-6xl'"
    >
      <RouterView :key="page" />
    </main>

    <nav
      class="fixed inset-x-0 bottom-0 z-40 flex bg-sidebar pb-[env(safe-area-inset-bottom)] text-sidebar-foreground md:hidden"
    >
      <RouterLink
        v-for="link in links"
        :key="link.to"
        :to="link.to"
        class="flex min-w-0 flex-1 flex-col items-center gap-0.5 px-1 py-2 text-xs outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset"
        :class="link.active ? 'font-semibold' : 'text-sidebar-foreground/75'"
        :aria-current="link.active ? 'page' : undefined"
      >
        <span class="relative rounded-md px-4 py-1" :class="link.active && 'bg-sidebar-accent'"
          ><component :is="link.icon" class="size-5.5" /><span
            v-if="link.count"
            class="absolute -top-0.5 right-0.5 min-w-4.5 rounded-full bg-primary px-1 text-center text-xs leading-4.5 font-semibold text-primary-foreground tabular-nums"
            >{{ link.count }}</span
          ></span
        >
        <span class="max-w-full truncate">{{ link.label }}</span>
      </RouterLink>
      <UserMenu :user="session.user" tab />
    </nav>
  </div>
  <RouterView v-else />
  <Toaster
    position="top-center"
    :theme="theme === 'dark' ? 'dark' : 'light'"
    :toast-options="{
      classes: { toast: 'text-sm!', actionButton: 'h-9! bg-primary! px-3! text-sm! text-primary-foreground!' },
    }"
  />
</template>
