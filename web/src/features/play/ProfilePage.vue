<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { controlText, gameText, isImported, other, playerName } from '@/lib/chess'
import { dateText, locale, t } from '@/lib/i18n'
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

// The signs are those of tournament tables.
const outcomes = {
  won: { sign: '+', fill: 'bg-success', text: 'text-success' },
  drawn: { sign: '=', fill: 'bg-muted-foreground', text: 'text-muted-foreground' },
  lost: { sign: '−', fill: 'bg-destructive', text: 'text-destructive' },
  imported: { sign: '↓', fill: 'bg-info', text: 'text-info' },
}
type Outcome = keyof typeof outcomes
function outcomeOf(game: Game): Outcome {
  if (isImported(game)) return 'imported'
  if (game.result === '1/2-1/2') return 'drawn'
  return (game.result === '1-0') === (sideOf(game) === 'white') ? 'won' : 'lost'
}
const record = computed(() =>
  (['won', 'drawn', 'lost'] as const).map((key) => ({ key, count: profile.value![key], ...outcomes[key] })),
)

/** What a row shows, seen by the person whose page this is. */
function rowOf(game: Game) {
  const side = sideOf(game)
  const opponent = game[other(side)]
  const { change } = game[side]
  return {
    game,
    side,
    opponent,
    name: isImported(game) ? t('analysis') : playerName(game, opponent),
    outcome: outcomeOf(game),
    // The usual words for it speak of the opponent, which is wrong for whoever lost.
    reason: game.reason && !isImported(game) ? t(`by_${game.reason}`) : '',
    change: change < 0 ? `−${-change}` : change ? `+${change}` : '±0',
    changeColor: change < 0 ? 'text-destructive' : change ? 'text-success' : 'text-muted-foreground',
  }
}
function dayText(seconds: number) {
  const day = dateText(seconds)
  for (const ago of [0, 1]) {
    const date = new Date()
    date.setDate(date.getDate() - ago)
    if (day !== dateText(date.getTime() / 1000)) continue
    const word = new Intl.RelativeTimeFormat(locale.value, { numeric: 'auto' }).format(-ago, 'day')
    return word[0]!.toUpperCase() + word.slice(1)
  }
  return day
}
const days = computed(() => {
  const found = new Map<string, ReturnType<typeof rowOf>[]>()
  for (const game of games.value) {
    const day = dayText(game.ended_at)
    found.set(day, [...(found.get(day) ?? []), rowOf(game)])
  }
  return found
})
</script>

<template>
  <PageHeader v-if="own" :title="t('games')" />
  <BackButton v-else to="/friends" />
  <PageSkeleton v-if="!profile" :failed="failed" @retry="load" />
  <template v-else>
    <div
      class="mb-8 grid grid-cols-[minmax(0,1fr)] gap-x-10 gap-y-6 rounded-lg border bg-card p-4 sm:p-5 lg:grid-cols-[17rem_minmax(0,1fr)]"
    >
      <div class="flex flex-col gap-5">
        <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-5">
          <div class="flex min-w-0 flex-1 items-center gap-3 lg:basis-full">
            <PlayerAvatar :id="id" :name="profile.username" class="size-12 text-xl" />
            <component
              :is="own ? 'p' : 'h1'"
              class="min-w-0 text-lg leading-tight font-semibold tracking-tight wrap-anywhere"
              >{{ profile.username }}</component
            >
          </div>
          <dl class="max-lg:text-right">
            <dt class="text-sm text-muted-foreground">{{ t('rating') }}</dt>
            <dd class="text-3xl font-semibold tracking-tight tabular-nums lg:text-5xl">{{ profile.rating }}</dd>
          </dl>
        </div>
        <div class="mt-auto">
          <div class="mb-3 flex h-2.5 gap-0.5 overflow-hidden rounded-sm bg-muted" aria-hidden="true">
            <template v-for="r in record" :key="r.key">
              <div v-if="r.count" class="min-w-1" :class="r.fill" :style="{ flex: r.count }" />
            </template>
          </div>
          <dl class="flex justify-between gap-x-3 text-sm">
            <div v-for="r in record" :key="r.key">
              <dt class="flex items-center gap-1.5 text-muted-foreground">
                <span class="size-2.5 shrink-0 rounded-xs" :class="r.fill" />{{ t(r.key) }}
              </dt>
              <dd class="text-lg font-semibold tabular-nums">{{ r.count }}</dd>
            </div>
          </dl>
        </div>
      </div>
      <RatingChart v-if="profile.ratings.length" :ratings="profile.ratings" />
      <p v-else class="self-center text-sm text-muted-foreground lg:text-center">{{ t('noRatings') }}</p>
    </div>

    <h2 class="mb-3 text-lg font-semibold tracking-tight">{{ t('finishedGames') }}</h2>
    <EmptyState v-if="!games.length" :title="t('noFinished')" :text="t('noFinishedText')" />
    <div v-else class="@container divide-y overflow-hidden rounded-lg border bg-card">
      <section v-for="[day, rows] in days" :key="day">
        <h3 class="border-b bg-muted px-4 py-1.5 text-sm font-medium text-muted-foreground">{{ day }}</h3>
        <ul class="divide-y">
          <li v-for="r in rows" :key="r.game.id">
            <RouterLink
              :to="`/games/${r.game.id}`"
              class="grid grid-cols-[auto_auto_minmax(0,1fr)_auto] items-center gap-x-2.5 px-3 py-2.5 text-sm outline-none hover:bg-accent/50 focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset @2xl:grid-cols-[auto_auto_minmax(0,1fr)_5rem_9rem_5rem_2.5rem] @2xl:gap-x-3 @2xl:px-4"
            >
              <!-- The word for it follows below the name. -->
              <span
                aria-hidden="true"
                class="flex size-6 items-center justify-center rounded-sm text-base leading-none font-bold text-card"
                :class="outcomes[r.outcome].fill"
                >{{ outcomes[r.outcome].sign }}</span
              >
              <PlayerAvatar :id="r.opponent.id" :name="r.opponent.deleted ? '?' : r.name" />
              <span class="min-w-0">
                <span class="flex items-center gap-1.5">
                  <span class="truncate text-base leading-snug font-medium">{{ r.name }}</span>
                  <span
                    v-if="r.opponent.id && !r.opponent.deleted"
                    class="hidden shrink-0 text-muted-foreground tabular-nums @md:inline"
                    >{{ r.opponent.rating }}</span
                  >
                </span>
                <span class="block truncate text-muted-foreground"
                  ><span class="font-medium" :class="outcomes[r.outcome].text">{{ t(r.outcome) }}</span>
                  {{ r.reason }}</span
                >
              </span>
              <span class="hidden items-center gap-2 text-muted-foreground @2xl:flex"
                ><template v-if="r.outcome !== 'imported'"
                  ><span class="played" :class="r.side" />{{ t(r.side) }}</template
                ></span
              >
              <span class="hidden text-muted-foreground tabular-nums @2xl:block">{{
                r.outcome === 'imported' ? '' : gameText(r.game)
              }}</span>
              <span class="hidden text-right text-muted-foreground tabular-nums @2xl:block">{{
                t('moveCount', Math.ceil(r.game.moves.length / 2))
              }}</span>
              <span class="grid justify-items-end gap-0.5 tabular-nums">
                <span v-if="r.game.rated" class="font-semibold" :class="r.changeColor">{{ r.change }}</span>
                <span
                  v-if="r.outcome !== 'imported'"
                  class="flex items-center gap-1.5 text-muted-foreground @2xl:hidden"
                  ><span class="played" :class="r.side" /><span class="sr-only">{{ t(r.side) }}</span
                  >{{ controlText(r.game) }}</span
                >
              </span>
            </RouterLink>
          </li>
        </ul>
      </section>
    </div>
    <Button v-if="more" variant="outline" class="mt-4 max-sm:w-full" :disabled="loadingMore" @click="loadMore">{{
      t('loadMore')
    }}</Button>
  </template>
</template>

<style scoped>
@reference '../../style.css';
/* The color of the pieces, the same in both themes. */
.played {
  @apply size-3 shrink-0 rounded-xs border border-muted-foreground;
}
.played.white {
  background: #fff;
}
.played.black {
  background: #1c1f23;
}
</style>
