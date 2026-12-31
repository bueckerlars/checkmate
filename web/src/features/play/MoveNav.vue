<script setup lang="ts">
import { ChevronFirst, ChevronLast, ChevronLeft, ChevronRight } from '@lucide/vue'
import { useEventListener } from '@vueuse/core'
import { Button } from '@/components/ui/button'
import { t } from '@/lib/i18n'

/** `short` leaves out the ways to both ends. The keyboard and the list of moves still know them. */
const { first = 0, last } = defineProps<{ last: number; first?: number; short?: boolean }>()
/** Moves on the board. */
const ply = defineModel<number>('ply', { required: true })
const go = (to: number) => (ply.value = Math.min(Math.max(to, first), last))

useEventListener('keydown', (event) => {
  if (event.altKey || event.ctrlKey || event.metaKey) return
  if (
    (event.target as Element).closest?.('input, textarea, select, [role="dialog"], [role="alertdialog"], [role="menu"]')
  )
    return
  const to = { ArrowLeft: ply.value - 1, ArrowRight: ply.value + 1, Home: first, End: last }[event.key]
  if (to === undefined) return
  event.preventDefault()
  go(to)
})
</script>

<template>
  <Button
    v-if="!short"
    variant="secondary"
    class="flex-1 px-0"
    :disabled="ply === first"
    :aria-label="t('firstMove')"
    :title="t('firstMove')"
    @click="go(first)"
    ><ChevronFirst class="size-5"
  /></Button>
  <Button
    variant="secondary"
    class="flex-1 px-0"
    :disabled="ply === first"
    :aria-label="t('previousMove')"
    :title="t('previousMove')"
    @click="go(ply - 1)"
    ><ChevronLeft class="size-5"
  /></Button>
  <Button
    variant="secondary"
    class="flex-1 px-0"
    :disabled="ply === last"
    :aria-label="t('nextMove')"
    :title="t('nextMove')"
    @click="go(ply + 1)"
    ><ChevronRight class="size-5"
  /></Button>
  <Button
    v-if="!short"
    variant="secondary"
    class="flex-1 px-0"
    :disabled="ply === last"
    :aria-label="t('lastMove')"
    :title="t('lastMove')"
    @click="go(last)"
    ><ChevronLast class="size-5"
  /></Button>
</template>
