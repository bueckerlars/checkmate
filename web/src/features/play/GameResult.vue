<script setup lang="ts">
import { computed } from 'vue'
import { playerName } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis, Game } from '@/lib/types'

/** What a finished game brought: my new rating and how well both played. */
const props = defineProps<{ game: Game; analysis?: Analysis }>()
const mine = computed(() => (props.game.rated && props.game.me ? props.game[props.game.me] : undefined))
const done = computed(() => !!props.analysis && props.analysis.evaluations.length >= props.analysis.total)
</script>

<template>
  <dl class="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm">
    <template v-if="mine">
      <dt class="text-muted-foreground">{{ t('rating') }}</dt>
      <dd class="tabular-nums">
        <span class="font-semibold">{{ mine.rating + mine.change }}</span>&nbsp;
        <span
          class="font-medium"
          :class="mine.change > 0 ? 'text-success' : mine.change < 0 ? 'text-destructive' : 'text-muted-foreground'"
          >{{ mine.change > 0 ? '+' : mine.change < 0 ? '−' : '±' }}{{ Math.abs(mine.change) }}</span
        >
      </dd>
    </template>
    <!-- Missing without Stockfish. -->
    <template v-if="analysis && game.moves.length">
      <dt class="text-muted-foreground">{{ t('accuracy') }}</dt>
      <dd v-if="done" class="flex flex-wrap gap-x-4 tabular-nums">
        <span v-for="side in ['white', 'black'] as const" :key="side" class="flex min-w-0 gap-1.5"
          ><span class="truncate">{{ playerName(game, game[side]) }}</span>
          <span class="shrink-0 font-semibold">{{ Math.round(analysis[side]) }} %</span></span
        >
      </dd>
      <dd v-else class="text-muted-foreground">{{ t('judging') }}</dd>
    </template>
  </dl>
</template>
