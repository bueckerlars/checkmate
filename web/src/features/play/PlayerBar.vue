<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { playerName } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Color, Game } from '@/lib/types'

const props = defineProps<{ game: Game; side: Color; ms?: number; active: boolean }>()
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
</script>

<template>
  <div class="flex min-h-10 items-center gap-2.5">
    <span
      class="size-3.5 shrink-0 rounded-full border border-foreground/50"
      :class="side === 'white' ? 'bg-white' : 'bg-neutral-900'"
      role="img"
      :aria-label="t(side)"
    />
    <component
      :is="player.id && !player.deleted ? RouterLink : 'span'"
      :to="player.id && !player.deleted ? `/users/${player.id}` : undefined"
      class="min-w-0 truncate"
      :class="[active && 'font-semibold', player.id && !player.deleted && 'hover:underline']"
      >{{ name }}</component
    >
    <span v-if="player.id && !player.deleted" class="text-sm text-muted-foreground tabular-nums"
      >{{ player.rating }} <template v-if="change">({{ change }})</template></span
    >
    <span
      v-if="clock"
      role="timer"
      class="ml-auto rounded-md px-2.5 py-1 text-xl font-medium tabular-nums"
      :class="active ? (ms! < 20_000 ? 'bg-destructive text-white' : 'bg-primary text-primary-foreground') : 'bg-muted'"
      >{{ clock }}</span
    >
  </div>
</template>
