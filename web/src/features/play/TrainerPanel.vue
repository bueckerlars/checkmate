<script setup lang="ts">
import { Settings2 } from '@lucide/vue'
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
}>()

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
  <section class="text-sm" :aria-label="t('trainer')">
    <div class="flex min-h-9 items-center gap-2">
      <MarkIcon v-if="verdict && shown.ratings" :mark="verdict.mark" named class="size-6" />
      <p class="min-w-0 flex-1 text-base leading-6 font-semibold" aria-live="polite">
        <template v-if="mine < 1">{{ t('trainer') }}</template>
        <template v-else
          ><span class="font-medium text-muted-foreground">{{ moveLabel(positions[mine]!, mine) }}</span
          >{{ ' ' }}<template v-if="shown.ratings">{{ verdict ? t(verdict.mark) : t('judging') }}</template></template
        >
      </p>
      <span v-if="verdict && shown.bar" class="text-muted-foreground tabular-nums">{{ verdict.evaluation }}</span>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            class="-mr-2 text-muted-foreground"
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
      <!-- What to do next matters more than what would have been better. -->
      <p v-if="tip" class="min-h-10">
        {{ t(`tip_${tip.about}`) }}
        <span v-if="tip.move" class="font-semibold">{{ t('tipMove', sanOf(positions[ply]!.fen, tip.move)) }}</span>
        <span v-else-if="tip.from" class="font-semibold">{{ t('tipFrom', tip.from) }}</span>
      </p>
      <p v-else class="min-h-10 text-muted-foreground">
        {{ mine < 1 ? t('trainerStart') : shown.better ? verdict?.better : '' }}
      </p>
      <p v-if="shown.threats" class="min-h-5 font-medium text-destructive">
        {{ threats.length ? t('threat', threats.map((m) => m.san).join(', ')) : '' }}
      </p>
    </div>
  </section>
</template>
