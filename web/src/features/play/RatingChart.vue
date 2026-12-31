<script setup lang="ts">
import { useElementSize } from '@vueuse/core'
import { computed, ref, useTemplateRef } from 'vue'
import { dateText, t } from '@/lib/i18n'

/** Unix time and the rating from then on. */
const props = defineProps<{ ratings: [number, number][] }>()

const HEIGHT = 160
const LEFT = 40
const box = useTemplateRef('box')
const { width } = useElementSize(box)

// One step per game: over time, a busy evening would be a single vertical line.
const scale = computed(() => {
  const values = props.ratings.map(([, rating]) => rating)
  const low = Math.floor((Math.min(...values) - 10) / 50) * 50
  const high = Math.ceil((Math.max(...values) + 10) / 50) * 50
  return {
    low,
    high,
    x: (i: number) => LEFT + (i / Math.max(values.length - 1, 1)) * Math.max(width.value - LEFT - 8, 0),
    y: (rating: number) => HEIGHT - 8 - ((rating - low) / (high - low)) * (HEIGHT - 16),
  }
})
const lines = computed(() => [scale.value.low, (scale.value.low + scale.value.high) / 2, scale.value.high])
const path = computed(() =>
  props.ratings.map(([, rating], i) => `${i ? 'L' : 'M'}${scale.value.x(i)},${scale.value.y(rating)}`).join(''),
)

const hovered = ref<number>()
const shown = computed(() => hovered.value ?? props.ratings.length - 1)
function hover(event: PointerEvent) {
  const x = event.clientX - box.value!.getBoundingClientRect().left - LEFT
  const last = props.ratings.length - 1
  hovered.value = Math.min(Math.max(Math.round((x / (width.value - LEFT - 8)) * last), 0), last)
}
</script>

<template>
  <figure>
    <figcaption class="mb-2 flex flex-wrap items-baseline justify-between gap-x-4">
      <span class="font-medium">{{ t('ratingHistory') }}</span>
      <span class="text-sm text-muted-foreground tabular-nums">{{
        t('ratingAfter', ratings[shown]![1], dateText(ratings[shown]![0]))
      }}</span>
    </figcaption>
    <div ref="box" class="touch-pan-y" @pointermove="hover" @pointerleave="hovered = undefined">
      <svg :width="width" :height="HEIGHT" aria-hidden="true" class="block">
        <g v-for="r in lines" :key="r">
          <line :x1="LEFT" :x2="width" :y1="scale.y(r)" :y2="scale.y(r)" class="stroke-border" />
          <text x="0" :y="scale.y(r) + 4" class="fill-muted-foreground text-xs tabular-nums">{{ r }}</text>
        </g>
        <path :d="path" fill="none" class="stroke-primary" stroke-width="2" stroke-linejoin="round" />
        <line
          v-if="hovered !== undefined"
          :x1="scale.x(shown)"
          :x2="scale.x(shown)"
          y1="8"
          :y2="HEIGHT - 8"
          class="stroke-muted-foreground"
        />
        <circle
          :cx="scale.x(shown)"
          :cy="scale.y(ratings[shown]![1])"
          r="4"
          class="fill-primary stroke-background"
          stroke-width="2"
        />
      </svg>
    </div>
  </figure>
</template>
