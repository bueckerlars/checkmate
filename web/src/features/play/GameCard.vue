<script setup lang="ts">
import { formatTimeAgoIntl, useIntervalFn, useNow } from '@vueuse/core'
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { gameText, myTurn, opponentOf, playerName, replay } from '@/lib/chess'
import { locale, t } from '@/lib/i18n'
import type { Game } from '@/lib/types'

const props = defineProps<{ game: Game }>()
const position = computed(() => replay(props.game.moves, props.game.start).at(-1)!)
const opponent = computed(() => opponentOf(props.game))
const name = computed(() => playerName(props.game, opponent.value))
const mine = computed(() => myTurn(props.game))
const now = useNow({ scheduler: (update) => useIntervalFn(update, 30_000) })
/** Empty during the first minute. */
const since = computed(() => {
  const turn = new Date(props.game.turn_at * 1000)
  if (now.value.getTime() - turn.getTime() < 60_000) return ''
  const options = { locale: locale.value, relativeTimeFormatOptions: { style: 'short', numeric: 'auto' } } as const
  return formatTimeAgoIntl(turn, options, now.value)
})
</script>

<template>
  <RouterLink
    :to="`/games/${game.id}`"
    class="group min-w-0 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-4 focus-visible:ring-offset-background"
  >
    <ChessBoard
      :position="position"
      :orientation="game.me || 'white'"
      still
      class="overflow-hidden rounded-md"
      :class="mine && 'ring-3 ring-primary'"
    />
    <div class="mt-3 flex items-center gap-2">
      <PlayerAvatar :id="opponent.id" :name="name" class="size-7 text-sm" />
      <p class="min-w-0 truncate font-medium group-hover:underline" :title="name">{{ name }}</p>
    </div>
    <p class="mt-1.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-sm text-muted-foreground">
      <span v-if="mine" class="rounded-sm bg-primary px-1.5 py-0.5 text-xs font-semibold text-primary-foreground">{{
        t('yourTurn')
      }}</span>
      <span v-else>{{ t('opponentTurn') }}</span>
      <span v-if="since">{{ since }}</span>
    </p>
    <p class="mt-1 text-sm text-muted-foreground">{{ gameText(game) }}</p>
  </RouterLink>
</template>
