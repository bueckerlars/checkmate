<script setup lang="ts">
import { SendHorizontal } from '@lucide/vue'
import { nextTick, ref, useTemplateRef, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { useBusy } from '@/lib/busy'
import { moveLabel, playerName, type Position } from '@/lib/chess'
import { t, timeText } from '@/lib/i18n'
import type { Game, Message } from '@/lib/types'

const props = defineProps<{ game: Game; positions: Position[]; send: (text: string) => Promise<unknown> }>()
const emit = defineEmits<{ jump: [ply: number] }>()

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
watch(
  () => props.game.messages.length,
  async () => {
    await nextTick()
    if (list.value) list.value.scrollTop = list.value.scrollHeight
  },
  { immediate: true },
)
</script>

<template>
  <section class="rounded-lg border bg-card">
    <h2 class="border-b px-3 py-2 text-sm font-medium">{{ t('chat') }}</h2>
    <ol ref="list" class="grid max-h-60 gap-3 overflow-y-auto p-3 text-sm" aria-live="polite">
      <li v-if="!game.messages.length" class="text-muted-foreground">{{ t('noMessages') }}</li>
      <li v-for="m in game.messages" :key="m.id" :title="timeText(m.created_at)">
        <div class="flex items-baseline justify-between gap-3">
          <span class="truncate font-medium" :class="mine(m) && 'text-primary'">{{ author(m) }}</span>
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
      <Button type="submit" size="icon" :disabled="busy || !text.trim()" :aria-label="t('send')"
        ><SendHorizontal
      /></Button>
    </form>
  </section>
</template>
