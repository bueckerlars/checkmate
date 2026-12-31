<script setup lang="ts">
import { computed, ref } from 'vue'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { evaluationText, moveLabel, playerName, sanOf, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis, Color, Game } from '@/lib/types'
import EvaluationGraph from './EvaluationGraph.vue'
import MarkIcon from './MarkIcon.vue'
import { isBad, isNotable } from './marks'

const props = defineProps<{ game: Game; analysis: Analysis; positions: Position[] }>()
const ply = defineModel<number>('ply', { required: true })
const showBest = defineModel<boolean>('showBest', { required: true })

const evaluations = computed(() => props.analysis.evaluations)
const done = computed(() => evaluations.value.length >= props.analysis.total)
const notable = computed(() =>
  props.analysis.marks.flatMap((mark, i) => (isNotable(mark) ? [{ ply: i + 1, mark }] : [])),
)

const hovered = ref<number>()
const shown = computed(() => Math.min(hovered.value ?? ply.value, evaluations.value.length - 1))
const label = computed(() => {
  const i = shown.value
  const e = evaluations.value[i]
  if (!e) return ''
  const mated = !!props.positions[i]!.move?.san.endsWith('#')
  return `${i ? moveLabel(props.positions[i]!) : t('atStart')}: ${evaluationText(e, mated)}`
})

/** How good the move on the board was, and what should have been played instead of a bad one. */
const verdict = computed(() => {
  const mark = props.analysis.marks[ply.value - 1]
  const best = evaluations.value[ply.value - 1]?.best
  if (!mark) return undefined
  return { mark, better: isBad(mark) && best ? t('bestWas', sanOf(props.positions[ply.value - 1]!.fen, best)) : '' }
})
const count = (side: Color, mark: string) =>
  props.analysis.marks.filter((m, i) => m === mark && props.positions[i]!.turn === side).length
const kinds = ['brilliant', 'great', 'best', 'inaccuracy', 'mistake', 'blunder'] as const
</script>

<template>
  <section class="grid gap-2 text-sm" :aria-label="t('analysis')">
    <div class="flex min-h-6 items-center justify-between gap-3">
      <span class="font-medium tabular-nums">{{ label }}</span>
      <Label for="best" class="gap-2 font-normal text-muted-foreground"
        >{{ t('showBest') }}<Switch id="best" v-model="showBest"
      /></Label>
    </div>
    <EvaluationGraph v-model:ply="ply" v-model:hovered="hovered" :analysis="analysis" :dots="notable" />
    <!-- Always there, so that nothing jumps from move to move. -->
    <p class="flex min-h-6 items-center gap-2">
      <template v-if="verdict">
        <MarkIcon :mark="verdict.mark" named class="size-5" />
        <span
          ><span class="font-semibold">{{ t(verdict.mark) }}</span
          ><template v-if="verdict.better">. {{ verdict.better }}</template></span
        >
      </template>
    </p>
    <table v-if="done" class="w-full table-fixed">
      <thead>
        <tr>
          <td />
          <th v-for="kind in kinds" :key="kind" scope="col" class="w-9 pb-1">
            <MarkIcon :mark="kind" class="mx-auto size-5" />
          </th>
        </tr>
      </thead>
      <tbody class="tabular-nums">
        <tr v-for="side in ['white', 'black'] as const" :key="side">
          <th scope="row" class="truncate py-0.5 text-left font-normal">{{ playerName(game, game[side]) }}</th>
          <td
            v-for="kind in kinds"
            :key="kind"
            class="text-center"
            :class="count(side, kind) ? 'font-medium' : 'text-muted-foreground'"
          >
            {{ count(side, kind) }}
          </td>
        </tr>
      </tbody>
    </table>
    <div v-else class="grid min-h-18 content-center gap-1.5">
      <p class="text-muted-foreground" role="status">{{ t('analysing', evaluations.length, analysis.total) }}</p>
      <progress
        class="h-1.5 w-full appearance-none overflow-hidden rounded-sm bg-muted [&::-moz-progress-bar]:bg-info [&::-webkit-progress-bar]:bg-muted [&::-webkit-progress-value]:bg-info"
        :value="evaluations.length"
        :max="analysis.total"
        :aria-label="t('analysis')"
      />
    </div>
  </section>
</template>
