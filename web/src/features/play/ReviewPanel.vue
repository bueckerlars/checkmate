<script setup lang="ts">
import { Check, ChevronRight, Lightbulb, Play, RotateCcw, X } from '@lucide/vue'
import type { PieceSymbol } from 'chess.js'
import { computed } from 'vue'
import { Button } from '@/components/ui/button'
import { moveLabel, sanOf, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis } from '@/lib/types'
import EvaluationGraph from './EvaluationGraph.vue'
import MarkIcon from './MarkIcon.vue'
import { isBad } from './marks'
import type { useReview } from './useReview'

/** `positions` belong to the line while there is one. */
const props = defineProps<{
  review: ReturnType<typeof useReview>
  positions: Position[]
  analysis?: Analysis
  /** The move of the game that the line replaces. */
  played: string
}>()
const { line, at, marks, highlights, upcoming, why, step, chosen, loading, stop, next, again, showBest } = props.review

const names = { k: 'king', q: 'queen', r: 'rook', b: 'bishop', n: 'knight', p: 'pawn' } as const
const nameOf = (p: { type: PieceSymbol; square: string }) => t('pieceOn', t(names[p.type]), p.square)

const mark = computed(() => (line.value ? undefined : marks.value?.[at.value - 1]))
const bad = computed(() => !!mark.value && isBad(mark.value))
const reason = computed(() => {
  const w = why.value
  if (!w) return mark.value === 'great' ? t('why_only') : ''
  switch (w.kind) {
    case 'mate':
      return t('why_mate')
    case 'pin':
    case 'skewer':
      return t(`why_${w.kind}`, nameOf(w.targets[0]!), nameOf(w.targets[1]!))
    case 'threat':
    case 'defence':
      return t(`why_${w.kind}`, w.moves.join(', '))
    default:
      return t(`why_${w.kind}`, w.targets.map(nameOf).join(', '))
  }
})
const done = computed(() => !!props.analysis && props.analysis.evaluations.length >= props.analysis.total)
const text = computed(() => {
  if (line.value) return reason.value
  if (!highlights.value.length) return t(done.value ? 'review_none' : 'judging')
  if (bad.value) {
    const best = props.analysis!.evaluations[at.value - 1]!.best
    return best ? t('bestWas', sanOf(props.positions[at.value - 1]!.fen, best)) : ''
  }
  return reason.value
})
const title = computed(() => {
  if (!line.value) return at.value ? moveLabel(props.positions[at.value]!, at.value) : t('gameReview')
  return t('instead', props.positions[line.value.from + 1]!.move!.san, props.played)
})
/** The better line up to the board. */
const shown = computed(() =>
  line.value
    ? props.positions
        .slice(line.value.from + 1, at.value + 1)
        .map((p, i) => (i && p.turn === 'white' ? p.move!.san : moveLabel(p, line.value!.from + 1 + i)))
        .join(' ')
    : '',
)
</script>

<template>
  <section class="text-sm" :aria-label="t('gameReview')">
    <div aria-live="polite">
      <div class="flex min-h-9 items-center gap-2">
        <MarkIcon v-if="line || mark" :mark="line ? 'best' : mark!" named class="size-6" />
        <p class="min-w-0 flex-1 text-base leading-6 font-semibold">
          {{ title }}<span v-if="mark" class="font-medium text-muted-foreground">{{ ' ' }}{{ t(mark) }}</span>
        </p>
        <Button
          variant="ghost"
          size="icon"
          class="-mr-2 text-muted-foreground"
          :aria-label="t('close')"
          :title="t('close')"
          @click="stop"
          ><X
        /></Button>
      </div>
      <!-- Always as high, so that the buttons stay under the finger. -->
      <div class="min-h-15">
        <p>{{ text }}</p>
        <p v-if="line" class="font-medium">{{ shown }}</p>
      </div>
    </div>
    <div v-if="line" class="flex gap-1.5">
      <!-- One button for all moves, so that it stays under the finger and keeps the focus. -->
      <Button v-if="at < positions.length - 1" class="flex-1" @click="step++"
        ><template v-if="at === line.from"><Play /> {{ t('playIt') }}</template
        ><template v-else>{{ t('resume') }} <ChevronRight /></template
      ></Button>
      <Button v-else variant="secondary" class="flex-1" @click="again"><RotateCcw /> {{ t('replayLine') }}</Button>
      <Button :variant="at < positions.length - 1 ? 'secondary' : 'default'" class="flex-1" @click="next"
        ><Check /> {{ t('understood') }}</Button
      >
    </div>
    <div v-else class="flex gap-1.5">
      <Button v-if="bad" class="flex-1" :disabled="loading" @click="showBest"
        ><Lightbulb /> {{ t('showBetter') }}</Button
      >
      <Button v-if="!upcoming && done" :variant="bad ? 'secondary' : 'default'" class="flex-1" @click="stop"
        ><Check /> {{ t('finish') }}</Button
      >
      <!-- Waits while the engine still looks for more. -->
      <Button v-else :variant="bad ? 'secondary' : 'default'" class="flex-1" :disabled="!upcoming" @click="next"
        >{{ t('resume') }} <ChevronRight
      /></Button>
    </div>
    <EvaluationGraph v-if="analysis" v-model:ply="chosen" class="mt-3" :analysis="analysis" :dots="highlights" />
  </section>
</template>
