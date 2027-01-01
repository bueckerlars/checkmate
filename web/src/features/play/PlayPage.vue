<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { controlText, myTurn, replay } from '@/lib/chess'
import { t } from '@/lib/i18n'
import { lobby } from '@/lib/live'
import { session } from '@/lib/session'
import type { Challenge, User } from '@/lib/types'
import GameCard from './GameCard.vue'
import QuickStart from './QuickStart.vue'
import { friends } from './newGame'

const router = useRouter()

const incoming = (c: Challenge) => c.to === session.user?.id
/** First what waits for me, then what waits for others. */
const groups = computed(() => {
  const { games = [], challenges = [] } = lobby.value ?? {}
  // A running clock is more urgent than a game without a limit.
  const sorted = [...games].sort((a, b) => Number(!!b.initial) - Number(!!a.initial) || b.turn_at - a.turn_at)
  return [true, false].map((mine) => ({
    mine,
    games: sorted.filter((g) => myTurn(g) === mine),
    challenges: challenges.filter((c) => incoming(c) === mine),
  }))
})
const empty = computed(() => !lobby.value?.games.length && !lobby.value?.challenges.length)
const calm = computed(() => !groups.value[0]!.games.length && !groups.value[0]!.challenges.length)
const start = replay([])[0]!

const [busy, answer] = useBusy(async (challenge: Challenge, accept: boolean) => {
  if (!accept) return api('DELETE', `/challenges/${challenge.id}`)
  const { game } = await api<{ game: number }>('POST', `/challenges/${challenge.id}/accept`)
  await router.push(`/games/${game}`)
})

const [ending, endOnboarding] = useBusy(async () => {
  session.user = await api<User>('PUT', '/me/onboarding', { step: '' })
})

function details(c: Challenge) {
  // The color belongs to whoever sent it.
  const mine = c.color && (incoming(c) === (c.color === 'white') ? 'black' : 'white')
  return [controlText(c), t(c.rated ? 'rated' : 'unrated'), mine ? t('youPlay', t(mine)) : t('randomColor')].join(', ')
}
</script>

<template>
  <PageHeader :title="t('play')">
    <!-- Wide screens always show the quick start. -->
    <Button v-if="lobby && !empty" as-child variant="outline" class="lg:hidden"
      ><RouterLink to="/games/new">{{ t('newGame') }}</RouterLink></Button
    >
  </PageHeader>
  <section
    v-if="session.user?.onboarding"
    :aria-label="t('welcomeOpen')"
    class="mb-8 flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-lg border bg-card p-4"
  >
    <div class="min-w-0 flex-1 basis-60">
      <p class="font-medium">{{ t('welcomeOpen') }}</p>
      <p class="text-sm text-muted-foreground">{{ t('welcomeOpenText') }}</p>
    </div>
    <div class="flex flex-wrap gap-2">
      <Button as-child variant="outline"
        ><RouterLink to="/welcome">{{ t('welcomeResume') }}</RouterLink></Button
      >
      <Button variant="ghost" :disabled="ending" @click="endOnboarding">{{ t('welcomeDismiss') }}</Button>
    </div>
  </section>
  <PageSkeleton v-if="!lobby" :rows="2" />
  <div
    v-else
    class="grid gap-x-10 gap-y-8 lg:grid-rows-[auto_1fr]"
    :class="!empty ? 'lg:grid-cols-[minmax(0,1fr)_20rem]' : 'items-center md:grid-cols-2'"
  >
    <!-- Phones only show the first two ranks, so that the choices stay on the screen. -->
    <div v-if="empty" class="relative overflow-hidden rounded-md max-md:aspect-4/1">
      <ChessBoard :position="start" orientation="white" still class="max-md:absolute! max-md:bottom-0" />
    </div>
    <template v-for="g in groups" :key="String(g.mine)">
      <section
        v-if="!g.mine"
        class="min-w-0"
        :class="!empty && 'self-start lg:sticky lg:top-8 lg:col-start-2 lg:row-span-2 lg:row-start-1'"
      >
        <h2 v-if="!empty" class="mb-3 text-lg font-semibold tracking-tight">{{ t('newGame') }}</h2>
        <template v-else>
          <h2 class="text-xl font-semibold tracking-tight text-balance md:text-2xl">{{ t('whoToPlay') }}</h2>
          <p class="mt-1 text-muted-foreground">
            {{ friends.length ? t('noGames') : session.engine ? t('firstRunText') : '' }}
          </p>
        </template>
        <QuickStart :class="empty && 'mt-5'" :calm="calm" />
      </section>
      <section v-if="g.games.length || g.challenges.length" class="min-w-0 lg:col-start-1">
        <h2 class="mb-3 text-lg font-semibold tracking-tight">{{ t(g.mine ? 'waitsForMe' : 'waitsForOthers') }}</h2>
        <ul v-if="g.challenges.length" class="mb-6 divide-y rounded-lg border bg-card">
          <li v-for="c in g.challenges" :key="c.id" class="flex flex-wrap items-center gap-x-4 gap-y-3 p-4">
            <div class="flex min-w-0 flex-1 basis-60 items-center gap-3">
              <PlayerAvatar
                :id="g.mine ? c.from : c.to"
                :name="g.mine ? c.from_name : c.to_name"
                :class="g.mine && 'size-11 text-lg'"
              />
              <div class="min-w-0">
                <p class="font-medium wrap-break-word">
                  {{ g.mine ? t('challengeFrom', c.from_name) : t('challengeTo', c.to_name) }}
                </p>
                <p class="text-sm text-muted-foreground">{{ details(c) }}</p>
              </div>
            </div>
            <div class="flex gap-2 max-sm:w-full">
              <Button v-if="g.mine" class="max-sm:flex-1" :disabled="busy" @click="answer(c, true)">{{
                t('accept')
              }}</Button>
              <Button variant="outline" class="max-sm:flex-1" :disabled="busy" @click="answer(c, false)">{{
                t(g.mine ? 'decline' : 'withdraw')
              }}</Button>
            </div>
          </li>
        </ul>
        <div
          v-if="g.games.length"
          class="grid grid-cols-2 gap-x-4 gap-y-6"
          :class="(g.games.length > 2 || (!g.mine && !calm)) && 'sm:grid-cols-3'"
        >
          <GameCard v-for="game in g.games" :key="game.id" :game="game" />
        </div>
      </section>
    </template>
  </div>
</template>
