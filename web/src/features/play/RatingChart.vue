<script setup lang="ts">
import { useElementSize } from '@vueuse/core'
import { computed, ref, useTemplateRef } from 'vue'
import { dateText, t } from '@/lib/i18n'

/** Unix time and the rating from then on. */
const props = defineProps<{ ratings: [number, number][] }>()

const HEIGHT = 168
const LEFT = 44
const RIGHT = 8
const box = useTemplateRef('box')
const { width } = useElementSize(box)

const last = computed(() => props.ratings.length - 1)
const inner = computed(() => Math.max(width.value - LEFT - RIGHT, 0))

// One step per game: over time, a busy evening would be a single vertical line.
const scale = computed(() => {
  const values = props.ratings.map(([, rating]) => rating)
  const [min, max] = [Math.min(...values) - 5, Math.max(...values) + 5]
  // The smallest round step that needs at most six lines.
  const step =
    [50, 100, 200, 500].find((s) => Math.ceil(max / s) - Math.floor(min / s) <= 5) ?? Math.ceil((max - min) / 1000) * 500 // prettier-ignore
  const low = Math.floor(min / step) * step
  const high = Math.ceil(max / step) * step
  return {
    lines: Array.from({ length: (high - low) / step + 1 }, (_, i) => low + i * step),
    x: (i: number) => LEFT + (last.value ? i / last.value : 0.5) * inner.value,
    y: (rating: number) => HEIGHT - 8 - ((rating - low) / (high - low)) * (HEIGHT - 16),
  }
})
const path = computed(() =>
  props.ratings.map(([, rating], i) => `${i ? 'L' : 'M'}${scale.value.x(i)},${scale.value.y(rating)}`).join(''),
)

const chosen = ref<number>()
const shown = computed(() => Math.min(chosen.value ?? last.value, last.value))
const text = computed(() => t('ratingAfter', props.ratings[shown.value]![1], dateText(props.ratings[shown.value]![0])))
const choose = (i: number) => (chosen.value = Math.min(Math.max(i, 0), last.value))
function point(event: PointerEvent) {
  const x = event.clientX - box.value!.getBoundingClientRect().left - LEFT
  if (inner.value) choose(Math.round((x / inner.value) * last.value))
}
// A finger leaves with every tap, and the value should stay readable.
function leave(event: PointerEvent) {
  if (event.pointerType === 'mouse') chosen.value = undefined
}
function press(event: KeyboardEvent) {
  const to = {
    ArrowLeft: shown.value - 1,
    ArrowDown: shown.value - 1,
    ArrowRight: shown.value + 1,
    ArrowUp: shown.value + 1,
    PageDown: shown.value - 10,
    PageUp: shown.value + 10,
    Home: 0,
    End: last.value,
  }[event.key]
  if (to === undefined) return
  event.preventDefault()
  choose(to)
}
</script>

<template>
  <figure class="min-w-0">
    <figcaption class="mb-2 flex flex-wrap items-baseline justify-between gap-x-4 text-sm">
      <span class="text-muted-foreground">{{ t('ratingHistory') }}</span>
      <span class="font-medium tabular-nums">{{ text }}</span>
    </figcaption>
    <div
      ref="box"
      class="touch-pan-y rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-4 focus-visible:ring-offset-card"
      role="slider"
      tabindex="0"
      :aria-label="t('ratingHistory')"
      aria-valuemin="1"
      :aria-valuemax="ratings.length"
      :aria-valuenow="shown + 1"
      :aria-valuetext="text"
      @pointerdown="point"
      @pointermove="point"
      @pointerleave="leave"
      @keydown="press"
      @blur="chosen = undefined"
    >
      <svg :width="width" :height="HEIGHT" aria-hidden="true" class="block">
        <g v-for="r in scale.lines" :key="r">
          <line :x1="LEFT" :x2="width" :y1="scale.y(r)" :y2="scale.y(r)" class="stroke-border" />
          <text x="0" :y="scale.y(r) + 4" class="fill-muted-foreground text-xs tabular-nums">{{ r }}</text>
        </g>
        <line
          v-if="chosen !== undefined"
          :x1="scale.x(shown)"
          :x2="scale.x(shown)"
          y1="8"
          :y2="HEIGHT - 8"
          class="stroke-muted-foreground"
        />
        <path :d="path" fill="none" class="stroke-info" stroke-width="2" stroke-linejoin="round" />
        <circle
          :cx="scale.x(shown)"
          :cy="scale.y(ratings[shown]![1])"
          r="5"
          class="fill-info stroke-card"
          stroke-width="2"
        />
      </svg>
      <div v-if="last" class="flex justify-between pl-11 text-xs text-muted-foreground" aria-hidden="true">
        <span>{{ dateText(ratings[0]![0]) }}</span>
        <span v-if="dateText(ratings[0]![0]) !== dateText(ratings[last]![0])">{{ dateText(ratings[last]![0]) }}</span>
      </div>
    </div>
  </figure>
</template>
