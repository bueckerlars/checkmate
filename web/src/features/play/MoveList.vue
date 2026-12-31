<script setup lang="ts">
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { moveNumber, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Mark } from '@/lib/types'
import MarkIcon from './MarkIcon.vue'
import { isNotable } from './marks'

const props = defineProps<{ positions: Position[]; marks?: (Mark | undefined)[] }>()
/** Moves on the board. */
const ply = defineModel<number>('ply', { required: true })

const rows = computed(() => {
  const moves = props.positions.slice(1).map((p, i) => ({ ply: i + 1, san: p.move!.san, mark: props.marks?.[i] }))
  // The place of White stays empty if Black begins.
  if (moves.length && props.positions[0]!.turn === 'black') moves.unshift({ ply: -1, san: '…', mark: undefined })
  return Array.from({ length: Math.ceil(moves.length / 2) }, (_, i) => moves.slice(2 * i, 2 * i + 2))
})

const first = computed(() => moveNumber(props.positions[0]!.fen))

// Only the list scrolls, never the page: down next to the board, sideways below it.
const list = useTemplateRef('list')
watch(
  // The marks make the line longer, but not the column.
  [ply, () => props.marks],
  async ([now], [before]) => {
    await nextTick()
    const box = list.value
    if (!box) return
    const current = box.querySelector<HTMLElement>('[aria-current]')
    if (now !== before) box.scrollTop = current ? current.offsetTop - box.clientHeight / 2 : 0
    box.scrollLeft = current ? current.offsetLeft - (box.clientWidth - current.offsetWidth) / 2 : 0
  },
  { immediate: true, flush: 'post' },
)
</script>

<template>
  <section :aria-label="t('moves')" class="flex min-w-0 flex-col">
    <ol ref="list" class="relative flex overflow-auto text-sm max-lg:h-11 lg:block lg:min-h-0 lg:flex-1 lg:p-2">
      <li v-if="!rows.length" class="px-2 text-muted-foreground max-lg:self-center lg:py-1.5">{{ t('noMoves') }}</li>
      <li
        v-for="(row, i) in rows"
        :key="i"
        class="flex shrink-0 items-center lg:grid lg:grid-cols-[2rem_1fr_1fr] lg:rounded-md lg:even:bg-muted/50"
      >
        <span class="text-right text-muted-foreground tabular-nums max-lg:pl-2">{{ first + i }}.</span>
        <button
          v-for="m in row"
          :key="m.ply"
          type="button"
          :disabled="m.ply < 0"
          class="flex h-9 items-center gap-1.5 rounded-md px-2 text-left font-medium outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset disabled:pointer-events-none max-lg:min-w-11 lg:ml-1.5 lg:h-8 lg:pointer-coarse:h-11"
          :class="m.ply === ply && 'bg-info text-info-foreground hover:bg-info'"
          :aria-current="m.ply === ply || undefined"
          @click="ply = m.ply"
        >
          {{ m.san }}<MarkIcon v-if="m.mark && isNotable(m.mark)" :mark="m.mark" class="size-4" />
        </button>
      </li>
    </ol>
  </section>
</template>
