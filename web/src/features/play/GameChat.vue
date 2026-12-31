<script setup lang="ts">
import { SendHorizontal } from '@lucide/vue'
import { useElementVisibility } from '@vueuse/core'
import { nextTick, ref, useTemplateRef, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useBusy } from '@/lib/busy'
import { moveLabel, playerName, type Position } from '@/lib/chess'
import { t, timeText } from '@/lib/i18n'
import type { Game, Message } from '@/lib/types'

const props = defineProps<{ game: Game; positions: Position[]; send: (text: string) => Promise<unknown> }>()
const emit = defineEmits<{ jump: [ply: number]; seen: [] }>()

const text = ref('')
const [busy, submit] = useBusy(async () => {
  if (!text.value.trim()) return
  await props.send(text.value.trim())
  text.value = ''
})

const author = (m: Message) =>
  playerName(props.game, props.game.white.id === m.user ? props.game.white : props.game.black)
const mine = (m: Message) => !!props.game.me && props.game[props.game.me].id === m.user
const place = (m: Message) =>
  m.ply && props.positions[m.ply] ? t('atMove', moveLabel(props.positions[m.ply]!, m.ply)) : t('atStart')

const list = useTemplateRef('list')
const visible = useElementVisibility(list)
watch([visible, () => props.game.messages.length], async () => {
  if (!visible.value) return
  emit('seen')
  await nextTick()
  if (list.value) list.value.scrollTop = list.value.scrollHeight
})
</script>

<template>
  <section class="flex flex-col max-lg:rounded-lg max-lg:border max-lg:bg-card" :aria-label="t('chat')">
    <h2 class="px-3 pt-2.5 text-sm font-semibold lg:hidden">{{ t('chat') }}</h2>
    <ol
      ref="list"
      class="grid min-h-0 flex-1 content-start gap-3 overflow-y-auto p-3 text-sm max-lg:max-h-60"
      aria-live="polite"
    >
      <li v-if="!game.messages.length" class="text-muted-foreground">{{ t('noMessages') }}</li>
      <li v-for="m in game.messages" :key="m.id" :title="timeText(m.created_at)">
        <div class="flex items-baseline justify-between gap-3">
          <span class="truncate font-medium" :class="mine(m) && 'text-info'">{{ author(m) }}</span>
          <button
            type="button"
            class="shrink-0 rounded text-xs text-muted-foreground underline-offset-2 outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
            @click="emit('jump', m.ply)"
          >
            {{ place(m) }}
          </button>
        </div>
        <p class="wrap-anywhere whitespace-pre-wrap">{{ m.text }}</p>
      </li>
    </ol>
    <form v-if="game.me" class="flex gap-2 border-t p-2" @submit.prevent="submit">
      <Input
        v-model="text"
        maxlength="500"
        autocomplete="off"
        :aria-label="t('writeMessage')"
        :placeholder="t('writeMessage')"
      />
      <Button type="submit" variant="secondary" size="icon" :disabled="busy || !text.trim()" :aria-label="t('send')"
        ><SendHorizontal
      /></Button>
    </form>
  </section>
</template>
