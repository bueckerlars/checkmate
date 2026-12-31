<script setup lang="ts">
import { useElementSize } from '@vueuse/core'
import { computed, useTemplateRef } from 'vue'
import { whiteChance } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis, Mark } from '@/lib/types'
import { markColor } from './marks'

/** Who stood better during the game, with a dot for each move worth a look. */
const props = defineProps<{ analysis: Analysis; dots: { ply: number; mark: Mark }[] }>()
const ply = defineModel<number>('ply', { required: true })
const hovered = defineModel<number>('hovered')

const HEIGHT = 80
const NEAR = 10 // pixels around a dot that belong to it
const box = useTemplateRef('box')
const { width } = useElementSize(box)

const evaluations = computed(() => props.analysis.evaluations)
const x = (i: number) => 4 + (i / Math.max(props.analysis.total - 1, 1)) * Math.max(width.value - 8, 0)
const y = (i: number) => 4 + (1 - whiteChance(evaluations.value[i]!)) * (HEIGHT - 8)
const line = computed(() => evaluations.value.map((_, i) => `${i ? 'L' : 'M'}${x(i)},${y(i)}`).join(''))
const area = computed(() =>
  evaluations.value.length
    ? `${line.value}L${x(evaluations.value.length - 1)},${HEIGHT / 2}L${x(0)},${HEIGHT / 2}Z`
    : '',
)
const shown = computed(() => Math.min(hovered.value ?? ply.value, evaluations.value.length - 1))
const at = (event: PointerEvent) => {
  const left = event.clientX - box.value!.getBoundingClientRect().left
  const share = (left - 4) / (width.value - 8)
  const exact = Math.min(Math.max(Math.round(share * (props.analysis.total - 1)), 0), evaluations.value.length - 1)
  const away = (i: number) => Math.abs(x(i) - left)
  const dot = props.dots.map((d) => d.ply).sort((a, b) => away(a) - away(b))[0]
  return dot !== undefined && away(dot) <= NEAR ? dot : exact
}
</script>

<template>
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
      <path :d="area" class="fill-info/15" />
      <path :d="line" fill="none" class="stroke-info" stroke-width="2" stroke-linejoin="round" />
      <line :x1="x(shown)" :x2="x(shown)" y1="0" :y2="HEIGHT" class="stroke-muted-foreground" />
      <circle
        v-for="d in dots"
        :key="d.ply"
        :cx="x(d.ply)"
        :cy="y(d.ply)"
        :r="d.ply === ply ? 6 : 4"
        class="stroke-card"
        stroke-width="2"
        :fill="markColor(d.mark)"
      />
    </svg>
  </div>
</template>
