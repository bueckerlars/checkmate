<script setup lang="ts">
import { Lightbulb, Settings2 } from '@lucide/vue'
import type { Move } from 'chess.js'
import { computed } from 'vue'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuCheckboxItem,
  DropdownMenuContent,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { evaluationText, moveLabel, sanOf, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Analysis, Color, Hint } from '@/lib/types'
import MarkIcon from './MarkIcon.vue'
import { options, shown } from './trainer'

const props = defineProps<{
  side: Color
  analysis?: Analysis
  positions: Position[]
  ply: number
  threats: Move[]
  tip?: Hint
  canAsk: boolean
}>()
defineEmits<{ ask: [] }>()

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
  const mark = props.analysis!.marks[mine.value - 1]
  if (!mark) return undefined
  const best = mark === 'brilliant' || mark === 'great' || mark === 'best'
  return {
    mark,
    better: best || !before.best ? '' : t('bestWas', sanOf(props.positions[mine.value - 1]!.fen, before.best)),
    evaluation: evaluationText(after, position.move.san.endsWith('#')),
  }
})
</script>

<template>
  <section class="rounded-lg border bg-card p-3 text-sm" :aria-label="t('trainer')">
    <div class="flex items-center gap-3">
      <span class="font-medium">{{ mine < 1 ? t('trainer') : moveLabel(positions[mine]!, mine) }}</span>
      <span v-if="verdict && shown.bar" class="text-muted-foreground tabular-nums">{{ verdict.evaluation }}</span>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button
            variant="ghost"
            size="icon-sm"
            class="ml-auto"
            :aria-label="t('trainerShows')"
            :title="t('trainerShows')"
            ><Settings2
          /></Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-56">
          <!-- Stays open, because one often changes more than one. -->
          <DropdownMenuCheckboxItem v-for="o in options" :key="o" v-model="shown[o]" @select.prevent>{{
            t(`show_${o}`)
          }}</DropdownMenuCheckboxItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
    <!-- The lines are there at any time, so that nothing jumps with every move. -->
    <div aria-live="polite">
      <p v-if="mine < 1" class="text-muted-foreground">{{ t('trainerStart') }}</p>
      <template v-else>
        <p v-if="shown.ratings" class="mt-1 flex min-h-6 items-center gap-2 text-base font-semibold">
          <MarkIcon v-if="verdict" :mark="verdict.mark" named class="size-6" />{{
            verdict ? t(verdict.mark) : t('judging')
          }}
        </p>
        <p v-if="shown.better" class="min-h-5 text-muted-foreground">{{ verdict?.better }}</p>
      </template>
      <p v-if="shown.threats" class="min-h-5">
        {{ threats.length ? t('threat', threats.map((m) => m.san).join(', ')) : '' }}
      </p>
      <p v-if="tip" class="mt-2 border-t pt-2">
        {{ t(`tip_${tip.about}`) }}
        <span v-if="tip.move" class="font-medium">{{ t('tipMove', sanOf(positions[ply]!.fen, tip.move)) }}</span>
        <span v-else-if="tip.from" class="font-medium">{{ t('tipFrom', tip.from) }}</span>
      </p>
    </div>
    <Button v-if="!tip?.move" variant="outline" size="sm" class="mt-2" :disabled="!canAsk" @click="$emit('ask')"
      ><Lightbulb /> {{ t(!tip ? 'tip' : tip.from ? 'showMove' : 'showPiece') }}</Button
    >
  </section>
</template>
