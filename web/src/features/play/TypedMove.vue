<script setup lang="ts">
import { Keyboard } from '@lucide/vue'
import { ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { readMove } from '@/lib/chess'
import { errorText, t } from '@/lib/i18n'

/** Dragging needs eyes and a steady hand, typing does not. */
const props = defineProps<{ fen: string; ready: boolean }>()
const emit = defineEmits<{ play: [uci: string] }>()

const typed = ref('')
const wrong = ref(false)
watch(typed, () => (wrong.value = false))
function submit() {
  if (!props.ready || !typed.value.trim()) return
  const uci = readMove(props.fen, typed.value.trim())
  wrong.value = !uci
  if (!uci) return
  typed.value = ''
  emit('play', uci)
}
</script>

<template>
  <form @submit.prevent="submit">
    <div class="relative flex items-center gap-2">
      <Keyboard class="pointer-events-none absolute left-2 size-4 text-muted-foreground" />
      <!-- Not disabled while the opponent thinks, because that would take the focus away. -->
      <Input
        v-model="typed"
        class="border-transparent bg-transparent pl-8 shadow-none dark:bg-transparent"
        autocomplete="off"
        autocapitalize="none"
        spellcheck="false"
        :readonly="!ready"
        :aria-label="t('typeMove')"
        :placeholder="t('typeMove')"
        :aria-invalid="wrong || undefined"
      />
      <Button v-if="typed.trim()" type="submit" variant="secondary">{{ t('playMove') }}</Button>
    </div>
    <p v-if="wrong" class="px-2 pt-1 text-sm text-destructive" role="alert">{{ errorText('illegal_move') }}</p>
  </form>
</template>
