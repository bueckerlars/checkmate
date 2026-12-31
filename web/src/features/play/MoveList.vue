<script setup lang="ts">
import { ChevronFirst, ChevronLast, ChevronLeft, ChevronRight } from '@lucide/vue'
import { useEventListener } from '@vueuse/core'
import { computed, nextTick, useTemplateRef, watch } from 'vue'
import { Button } from '@/components/ui/button'
import type { Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Mark } from '@/lib/types'
import { marks as looks } from './marks'

const props = defineProps<{ positions: Position[]; marks?: Mark[] }>()
/** Moves on the board. */
const ply = defineModel<number>('ply', { required: true })
const last = computed(() => props.positions.length - 1)
const go = (to: number) => (ply.value = Math.min(Math.max(to, 0), last.value))

const rows = computed(() => {
  const moves = props.positions
    .slice(1)
    .map((p, i) => ({ ply: i + 1, san: p.move!.san, mark: props.marks?.[i] || undefined }))
  return Array.from({ length: Math.ceil(moves.length / 2) }, (_, i) => moves.slice(2 * i, 2 * i + 2))
})

useEventListener('keydown', (event) => {
  if (event.altKey || event.ctrlKey || event.metaKey) return
  if (
    (event.target as Element).closest?.('input, textarea, select, [role="dialog"], [role="alertdialog"], [role="menu"]')
  )
    return
  const to = { ArrowLeft: ply.value - 1, ArrowRight: ply.value + 1, Home: 0, End: last.value }[event.key]
  if (to === undefined) return
  event.preventDefault()
  go(to)
})

// Only the list scrolls, never the page.
const list = useTemplateRef('list')
watch(
  ply,
  async () => {
    await nextTick()
    const current = list.value?.querySelector<HTMLElement>('[aria-current]')
    if (current) list.value!.scrollTop = current.offsetTop - list.value!.clientHeight / 2
    else if (list.value) list.value.scrollTop = 0
  },
  { immediate: true, flush: 'post' },
)
</script>

<template>
  <section :aria-label="t('moves')" class="rounded-lg border bg-card">
    <ol ref="list" class="relative max-h-44 overflow-y-auto p-2 text-sm lg:max-h-64">
      <li v-if="!rows.length" class="px-2 py-1 text-muted-foreground">{{ t('noMoves') }}</li>
      <li v-for="(row, i) in rows" :key="i" class="grid grid-cols-[2.25rem_1fr_1fr] items-center">
        <span class="text-right text-muted-foreground tabular-nums">{{ i + 1 }}.</span>
        <button
          v-for="m in row"
          :key="m.ply"
          type="button"
          class="ml-1.5 flex items-center gap-1.5 rounded px-2 py-1 text-left outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring"
          :class="m.ply === ply && 'bg-accent font-semibold'"
          :aria-current="m.ply === ply || undefined"
          @click="go(m.ply)"
        >
          {{ m.san
          }}<span v-if="m.mark" class="font-semibold" :class="looks[m.mark].text" :title="t(m.mark)"
            ><span aria-hidden="true">{{ looks[m.mark].sign }}</span
            ><span class="sr-only">{{ t(m.mark) }}</span></span
          >
        </button>
      </li>
    </ol>
    <div class="flex justify-center gap-1 border-t p-1">
      <Button variant="ghost" size="icon" :disabled="!ply" :aria-label="t('firstMove')" @click="go(0)"
        ><ChevronFirst
      /></Button>
      <Button variant="ghost" size="icon" :disabled="!ply" :aria-label="t('previousMove')" @click="go(ply - 1)"
        ><ChevronLeft
      /></Button>
      <Button variant="ghost" size="icon" :disabled="ply === last" :aria-label="t('nextMove')" @click="go(ply + 1)"
        ><ChevronRight
      /></Button>
      <Button variant="ghost" size="icon" :disabled="ply === last" :aria-label="t('lastMove')" @click="go(last)"
        ><ChevronLast
      /></Button>
    </div>
  </section>
</template>
