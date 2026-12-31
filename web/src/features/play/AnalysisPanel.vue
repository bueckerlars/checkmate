<script setup lang="ts">
import { useElementSize } from '@vueuse/core'
import { computed, ref, useTemplateRef } from 'vue'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { evaluationText, moveLabel, playerName, sanOf, whiteChance, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis, Game } from '@/lib/types'
import MarkIcon from './MarkIcon.vue'
import { isBad, isNotable, markColor } from './marks'

const props = defineProps<{ game: Game; analysis: Analysis; positions: Position[] }>()
const ply = defineModel<number>('ply', { required: true })
const showBest = defineModel<boolean>('showBest', { required: true })

const HEIGHT = 96
const box = useTemplateRef('box')
const { width } = useElementSize(box)

const evaluations = computed(() => props.analysis.evaluations)
const done = computed(() => evaluations.value.length >= props.analysis.total)
const x = (i: number) => 4 + (i / Math.max(props.analysis.total - 1, 1)) * Math.max(width.value - 8, 0)
const y = (i: number) => 4 + (1 - whiteChance(evaluations.value[i]!)) * (HEIGHT - 8)
const line = computed(() => evaluations.value.map((_, i) => `${i ? 'L' : 'M'}${x(i)},${y(i)}`).join(''))
const area = computed(() =>
  evaluations.value.length
    ? `${line.value}L${x(evaluations.value.length - 1)},${HEIGHT / 2}L${x(0)},${HEIGHT / 2}Z`
    : '',
)
const notable = computed(() =>
  props.analysis.marks.flatMap((mark, i) => (isNotable(mark) ? [{ ply: i + 1, mark }] : [])),
)

const hovered = ref<number>()
const shown = computed(() => Math.min(hovered.value ?? ply.value, evaluations.value.length - 1))
const at = (event: PointerEvent) => {
  const share = (event.clientX - box.value!.getBoundingClientRect().left - 4) / (width.value - 8)
  return Math.min(Math.max(Math.round(share * (props.analysis.total - 1)), 0), evaluations.value.length - 1)
}
const label = computed(() => {
  const i = shown.value
  const e = evaluations.value[i]
  if (!e) return ''
  const mated = props.game.reason === 'checkmate' && i === props.positions.length - 1
  return `${i ? moveLabel(props.positions[i]!, i) : t('atStart')}: ${evaluationText(e, mated)}`
})

/** How good the move on the board was, and what should have been played instead of a bad one. */
const verdict = computed(() => {
  const mark = props.analysis.marks[ply.value - 1]
  const best = evaluations.value[ply.value - 1]?.best
  if (!mark) return undefined
  return { mark, better: isBad(mark) && best ? t('bestWas', sanOf(props.positions[ply.value - 1]!.fen, best)) : '' }
})
const count = (side: 0 | 1, mark: string) => props.analysis.marks.filter((m, i) => m === mark && i % 2 === side).length
const rows = [
  { mark: 'brilliant', label: 'brilliant' },
  { mark: 'great', label: 'greatMoves' },
  { mark: 'best', label: 'bestMoves' },
  { mark: 'inaccuracy', label: 'inaccuracies' },
  { mark: 'mistake', label: 'mistakes' },
  { mark: 'blunder', label: 'blunders' },
] as const
</script>

<template>
  <section class="rounded-lg border bg-card p-3 text-sm">
    <div class="mb-2 flex flex-wrap items-baseline justify-between gap-x-3">
      <h2 class="font-medium">{{ t('analysis') }}</h2>
      <span class="text-muted-foreground tabular-nums">{{ label }}</span>
    </div>
    <div v-if="!done" class="mb-3">
      <p class="mb-1.5 text-muted-foreground" role="status">
        {{ t('analysing', evaluations.length, analysis.total) }}
      </p>
      <progress
        class="h-1.5 w-full accent-primary"
        :value="evaluations.length"
        :max="analysis.total"
        :aria-label="t('analysis')"
      />
    </div>
    <div
      ref="box"
      class="cursor-pointer touch-pan-y"
      :title="t('evaluationText')"
      @pointermove="hovered = at($event)"
      @pointerleave="hovered = undefined"
      @click="ply = at($event as PointerEvent)"
    >
      <svg
        v-if="evaluations.length"
        :width="width"
        :height="HEIGHT"
        class="block"
        role="img"
        :aria-label="`${t('evaluation')}. ${t('evaluationText')}`"
      >
        <line x1="0" :x2="width" :y1="HEIGHT / 2" :y2="HEIGHT / 2" class="stroke-border" />
        <path :d="area" class="fill-primary/15" />
        <path :d="line" fill="none" class="stroke-primary" stroke-width="2" stroke-linejoin="round" />
        <line :x1="x(shown)" :x2="x(shown)" y1="0" :y2="HEIGHT" class="stroke-muted-foreground" />
        <circle
          v-for="m in notable"
          :key="m.ply"
          :cx="x(m.ply)"
          :cy="y(m.ply)"
          r="4"
          class="stroke-card"
          stroke-width="2"
          :fill="markColor(m.mark)"
        />
      </svg>
    </div>
    <p v-if="verdict" class="mt-2 flex items-center gap-2">
      <MarkIcon :mark="verdict.mark" named class="size-5" />
      <span
        ><span class="font-semibold">{{ t(verdict.mark) }}</span
        ><template v-if="verdict.better">. {{ verdict.better }}</template></span
      >
    </p>
    <table v-if="done" class="mt-3 w-full table-fixed">
      <thead>
        <tr class="text-left">
          <td class="w-1/2" />
          <th scope="col" class="truncate pb-1 font-medium">{{ playerName(game, game.white) }}</th>
          <th scope="col" class="truncate pb-1 font-medium">{{ playerName(game, game.black) }}</th>
        </tr>
      </thead>
      <tbody class="tabular-nums">
        <tr>
          <th scope="row" class="py-0.5 text-left font-normal text-muted-foreground">{{ t('accuracy') }}</th>
          <td class="font-medium">{{ Math.round(analysis.white) }} %</td>
          <td class="font-medium">{{ Math.round(analysis.black) }} %</td>
        </tr>
        <tr v-for="r in rows" :key="r.mark">
          <th scope="row" class="py-0.5 text-left font-normal text-muted-foreground">
            <span class="flex items-center gap-1.5"
              ><MarkIcon :mark="r.mark" named class="size-4" />{{ t(r.label) }}</span
            >
          </th>
          <td>{{ count(0, r.mark) }}</td>
          <td>{{ count(1, r.mark) }}</td>
        </tr>
      </tbody>
    </table>
    <div class="mt-3 flex items-center justify-between gap-3">
      <Label for="best">{{ t('showBest') }}</Label>
      <Switch id="best" v-model="showBest" />
    </div>
  </section>
</template>
