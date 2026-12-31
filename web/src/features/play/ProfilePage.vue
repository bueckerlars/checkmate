<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { controlText, playerName } from '@/lib/chess'
import { dateText, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Color, Game, Profile } from '@/lib/types'
import RatingChart from './RatingChart.vue'

// My own games without an ID in the address, otherwise those of a friend.
const route = useRoute()
const id = Number(route.params.id) || session.user!.id
const own = id === session.user!.id

const profile = ref<Profile>()
const games = ref<Game[]>([])
const more = ref(false)

async function loadGames() {
  const page = await api<{ games: Game[]; more: boolean }>('GET', `/games?user=${id}&offset=${games.value.length}`)
  games.value.push(...page.games)
  more.value = page.more
}
const [failed, load] = useLoad(async () => {
  const loaded = await api<Profile>('GET', `/users/${id}`)
  games.value = []
  await loadGames()
  profile.value = loaded
  if (!own) document.title = `${loaded.username} · checkmate`
})
const [loadingMore, loadMore] = useBusy(loadGames)
onMounted(load)

const sideOf = (game: Game): Color => (game.white.id === id ? 'white' : 'black')
function outcome(game: Game) {
  if (game.result === '1/2-1/2') return 'drawn'
  return (game.result === '1-0') === (sideOf(game) === 'white') ? 'won' : 'lost'
}
const change = (n: number) => (n > 0 ? `+${n}` : String(n))
const record = computed(() => (['won', 'drawn', 'lost'] as const).map((k) => ({ key: k, count: profile.value![k] })))
</script>

<template>
  <PageHeader v-if="own" :title="t('games')" />
  <PageHeader v-else :title="profile?.username ?? t('games')" back="/friends" />
  <PageSkeleton v-if="!profile" :failed="failed" @retry="load" />
  <template v-else>
    <div class="mb-10 grid gap-x-12 gap-y-6 md:grid-cols-[auto_minmax(0,1fr)]">
      <dl class="flex flex-wrap gap-x-8 gap-y-3 md:max-w-60">
        <div class="basis-full">
          <dt class="text-sm text-muted-foreground">{{ t('rating') }}</dt>
          <dd class="text-5xl font-semibold tracking-tight">{{ profile.rating }}</dd>
        </div>
        <div v-for="r in record" :key="r.key">
          <dt class="text-sm text-muted-foreground">{{ t(r.key) }}</dt>
          <dd class="text-xl font-medium tabular-nums">{{ r.count }}</dd>
        </div>
      </dl>
      <RatingChart v-if="profile.ratings.length > 1" :ratings="profile.ratings" />
    </div>
    <h2 class="mb-3 font-medium">{{ t('finishedGames') }}</h2>
    <EmptyState v-if="!games.length" :title="t('noFinished')" :text="t('noFinishedText')" />
    <ul v-else class="divide-y rounded-lg border bg-card">
      <li v-for="g in games" :key="g.id">
        <RouterLink
          :to="`/games/${g.id}`"
          class="grid grid-cols-[1fr_auto] gap-x-4 px-4 py-3 outline-none hover:bg-accent/50 focus-visible:ring-2 focus-visible:ring-ring sm:grid-cols-[1fr_9rem_7rem]"
        >
          <span class="min-w-0">
            <span class="block truncate font-medium">{{
              t('versus', playerName(g, g.white), playerName(g, g.black))
            }}</span>
            <span class="block text-sm text-muted-foreground"
              >{{ controlText(g) }}, {{ t(g.rated ? 'rated' : 'unrated') }}</span
            >
          </span>
          <span class="text-right sm:text-left">
            <span class="block font-medium">{{ t(outcome(g)) }}</span>
            <span v-if="g.rated" class="block text-sm text-muted-foreground tabular-nums">{{
              change(g[sideOf(g)].change)
            }}</span>
          </span>
          <span class="hidden text-right text-sm text-muted-foreground sm:block">{{ dateText(g.ended_at) }}</span>
        </RouterLink>
      </li>
    </ul>
    <Button v-if="more" variant="outline" class="mt-4" :disabled="loadingMore" @click="loadMore">{{
      t('loadMore')
    }}</Button>
  </template>
</template>
