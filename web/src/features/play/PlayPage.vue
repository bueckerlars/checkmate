<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { controlText, myTurn } from '@/lib/chess'
import { t } from '@/lib/i18n'
import { lobby } from '@/lib/live'
import { session } from '@/lib/session'
import type { Challenge } from '@/lib/types'
import GameCard from './GameCard.vue'
import NewGameDialog from './NewGameDialog.vue'

const router = useRouter()
const creating = ref(false)
const games = computed(
  () =>
    lobby.value &&
    [...lobby.value.games].sort((a, b) => Number(myTurn(b)) - Number(myTurn(a)) || b.turn_at - a.turn_at),
)
const incoming = (c: Challenge) => c.to === session.user?.id

const [busy, answer] = useBusy(async (challenge: Challenge, accept: boolean) => {
  if (!accept) return api('DELETE', `/challenges/${challenge.id}`)
  const { game } = await api<{ game: number }>('POST', `/challenges/${challenge.id}/accept`)
  await router.push(`/games/${game}`)
})

function details(c: Challenge) {
  // The color belongs to whoever sent it.
  const mine = c.color && (incoming(c) === (c.color === 'white') ? 'black' : 'white')
  const color = mine ? t('youPlay', t(mine)) : `${t('color')}: ${t('random')}`
  return [controlText(c), t(c.rated ? 'rated' : 'unrated'), color].join(', ')
}
</script>

<template>
  <PageHeader :title="t('play')">
    <Button size="lg" @click="creating = true"><Plus /> {{ t('newGame') }}</Button>
  </PageHeader>
  <PageSkeleton v-if="!lobby || !games" :rows="2" />
  <template v-else>
    <section v-if="lobby.challenges.length" class="mb-8">
      <h2 class="mb-3 font-medium">{{ t('challenges') }}</h2>
      <ul class="divide-y rounded-lg border bg-card">
        <li v-for="c in lobby.challenges" :key="c.id" class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
          <div class="min-w-0 flex-1 basis-56">
            <p class="font-medium">
              {{ incoming(c) ? t('challengeFrom', c.from_name) : t('challengeTo', c.to_name) }}
            </p>
            <p class="text-sm text-muted-foreground">{{ details(c) }}</p>
          </div>
          <div class="flex gap-2">
            <Button v-if="incoming(c)" :disabled="busy" @click="answer(c, true)">{{ t('accept') }}</Button>
            <Button variant="outline" :disabled="busy" @click="answer(c, false)">{{
              t(incoming(c) ? 'decline' : 'withdraw')
            }}</Button>
          </div>
        </li>
      </ul>
    </section>
    <section>
      <h2 class="mb-3 font-medium">{{ t('runningGames') }}</h2>
      <EmptyState v-if="!games.length" :title="t('noGames')" :text="t('noGamesText')">
        <Button variant="outline" @click="creating = true">{{ t('newGame') }}</Button>
      </EmptyState>
      <div v-else class="grid grid-cols-2 gap-x-4 gap-y-6 lg:grid-cols-3">
        <GameCard v-for="g in games" :key="g.id" :game="g" />
      </div>
    </section>
  </template>
  <NewGameDialog v-model:open="creating" />
</template>
