<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { isImported, other, playerName } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Piece } from '@/lib/material'
import type { Color, Game } from '@/lib/types'

const props = defineProps<{
  game: Game
  side: Color
  ms?: number
  /** It is the turn of this player. */
  active: boolean
  /** What this player has captured, cheap pieces first. */
  captured: Piece[]
  /** Pawns ahead. */
  lead: number
  /** Nobody knows yet who gets which color. */
  undecided?: boolean
}>()
const player = computed(() => props.game[props.side])
const name = computed(() => playerName(props.game, player.value))
const change = computed(() => {
  const { change } = player.value
  return props.game.rated && props.game.result && props.game.result !== '*'
    ? change > 0
      ? `+${change}`
      : `${change}`
    : ''
})
const clock = computed(() => {
  if (props.ms === undefined) return ''
  const tenths = Math.ceil(props.ms / 100)
  const seconds = Math.floor(tenths / 10)
  const pad = (n: number) => String(n).padStart(2, '0')
  if (seconds < 20) return `0:${pad(seconds)}.${tenths % 10}`
  const hours = Math.floor(seconds / 3600)
  const minutes = Math.floor(seconds / 60) % 60
  return hours ? `${hours}:${pad(minutes)}:${pad(seconds % 60)}` : `${minutes}:${pad(seconds % 60)}`
})
/** Yellow only if I have to move. */
const clockLook = computed(() => {
  if (!props.active) return 'bg-muted text-muted-foreground'
  if (props.ms! < 20_000) return 'bg-destructive text-white dark:text-background'
  return props.side === props.game.me ? 'bg-primary text-primary-foreground' : 'bg-foreground text-background'
})
const roles = { p: 'pawn', n: 'knight', b: 'bishop', r: 'rook', q: 'queen' } as const
const capturedText = computed(() =>
  Object.entries(roles)
    .map(([piece, role]) => [props.captured.filter((p) => p === piece).length, t(role)] as const)
    .filter(([count]) => count)
    .map(([count, role]) => `${count} × ${role}`)
    .join(', '),
)
</script>

<template>
  <div class="flex h-11 items-center gap-2.5">
    <PlayerAvatar v-if="!isImported(game)" :id="player.id" :name="name" />
    <div class="min-w-0 flex-1">
      <p class="flex leading-5">
        <component
          :is="player.id && !player.deleted ? RouterLink : 'span'"
          :to="player.id && !player.deleted ? `/users/${player.id}` : undefined"
          class="min-w-0 truncate rounded font-semibold outline-none focus-visible:ring-2 focus-visible:ring-ring"
          :class="player.id && !player.deleted && 'hover:underline'"
          >{{ name }}</component
        >
      </p>
      <div class="flex h-5 items-center gap-1.5 text-sm text-muted-foreground tabular-nums">
        <span v-if="!isImported(game)" class="shrink-0" :class="{ 'sr-only': player.id && !player.deleted }">{{
          t(undecided ? 'randomColor' : side)
        }}</span>
        <span v-if="player.id && !player.deleted" class="shrink-0"
          >{{ player.rating }} <template v-if="change">({{ change }})</template></span
        >
        <div
          v-if="captured.length"
          class="cg-wrap min-w-0 overflow-hidden"
          role="img"
          :aria-label="t('captured', capturedText)"
        >
          <component
            :is="'piece'"
            v-for="(piece, i) in captured"
            :key="i"
            class="captured"
            :class="[roles[piece], other(side), i && (piece === captured[i - 1] ? '-ml-3' : '-ml-1')]"
          />
        </div>
        <span v-if="lead > 0" class="shrink-0 font-medium">+{{ lead }}</span>
      </div>
    </div>
    <span
      v-if="clock"
      role="timer"
      class="shrink-0 rounded-md px-3 py-1 text-2xl leading-8 font-semibold tabular-nums"
      :class="clockLook"
      >{{ clock }}</span
    >
  </div>
</template>

<style scoped>
/* Chessground makes it a block, and its styles win over the utilities. */
.cg-wrap {
  display: flex;
}
.cg-wrap piece.captured {
  position: static;
  width: 18px;
  height: 18px;
  flex: none;
}
/* The black pieces have no light edge of their own. */
.dark .cg-wrap piece.captured.black {
  filter: drop-shadow(0 0 1px rgb(255 255 255 / 90%)) drop-shadow(0 0 1px rgb(255 255 255 / 60%));
}
</style>
