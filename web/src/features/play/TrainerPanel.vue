<script setup lang="ts">
import { computed } from 'vue'
import { evaluationText, moveLabel, sanOf, uciOf, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis, Color } from '@/lib/types'
import { marks } from './marks'

const props = defineProps<{ side: Color; analysis?: Analysis; positions: Position[]; ply: number }>()

/** My last move up to the position on the board. */
const mine = computed(() => {
  const isMine = props.ply % 2 === (props.side === 'white' ? 1 : 0)
  return isMine ? props.ply : props.ply - 1
})
const verdict = computed(() => {
  const position = props.positions[mine.value]
  const before = props.analysis?.evaluations[mine.value - 1]
  const after = props.analysis?.evaluations[mine.value]
  if (!position?.move || !before || !after) return undefined
  const mark = props.analysis!.marks[mine.value - 1] || undefined
  const best = uciOf(position.move) === before.best
  return {
    mark,
    title: t(best ? 'bestMove' : (mark ?? 'goodMove')),
    better: best || !before.best ? '' : t('bestWas', sanOf(props.positions[mine.value - 1]!.fen, before.best)),
    evaluation: evaluationText(after, position.move.san.endsWith('#')),
  }
})
</script>

<template>
  <section class="rounded-lg border bg-card p-3 text-sm" :aria-label="t('trainer')" aria-live="polite">
    <p v-if="mine < 1" class="text-muted-foreground">{{ t('trainerStart') }}</p>
    <template v-else>
      <div class="flex items-baseline justify-between gap-3">
        <span class="font-medium">{{ moveLabel(positions[mine]!, mine) }}</span>
        <span v-if="verdict" class="text-muted-foreground tabular-nums">{{ verdict.evaluation }}</span>
      </div>
      <!-- Two lines at any time, so that nothing jumps with every move. -->
      <p class="mt-1 text-base font-semibold" :class="verdict?.mark && marks[verdict.mark].text">
        {{ verdict ? verdict.title : t('judging') }}
      </p>
      <p class="min-h-5 text-muted-foreground">{{ verdict?.better }}</p>
    </template>
  </section>
</template>
