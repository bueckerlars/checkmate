<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import ChessPiece from '@/components/ChessPiece.vue'
import { friendName, friends, lastSetup, setupText, useNewGame } from './newGame'

/** `calm` if nothing on the page is more urgent than a new game. */
const props = defineProps<{ calm: boolean }>()
const emit = defineEmits<{ open: [kind: 'friend' | 'engine' | 'trainer'] }>()

const last = computed(() => {
  const setup = lastSetup.value
  return setup && (setup.opponent ? friendName(setup.opponent) : session.engine) ? setup : undefined
})
const lastText = computed(() => {
  const { rated, color } = last.value!
  return [t('likeLast'), t(rated ? 'rated' : 'unrated'), color ? t('youPlay', t(color)) : t('randomColor')].join(', ')
})
const [busy, start] = useNewGame()

/** The most important one first. */
const entries = computed(() => {
  const friend = { kind: 'friend', piece: 'king', color: 'white' } as const
  const engine = [
    { kind: 'engine', piece: 'queen', color: 'black', title: t('playEngine'), text: t('playEngineText') },
    { kind: 'trainer', piece: 'knight', color: 'white', title: t('playCoach'), text: t('playCoachText') },
  ] as const
  if (friends.value.length)
    return [{ ...friend, title: t('playFriend'), text: t('playFriendText') }, ...(session.engine ? engine : [])]
  return [...(session.engine ? engine : []), { ...friend, title: t('inviteFriend'), text: t('inviteFriendText') }]
})
const lead = computed(() => props.calm && !last.value)
</script>

<template>
  <div class="@container">
    <div class="grid gap-2 @xl:grid-cols-2">
      <button
        v-if="last"
        type="button"
        :disabled="busy"
        class="flex min-w-0 items-center gap-3 rounded-lg p-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:opacity-50 @xl:col-span-2"
        :class="
          calm
            ? 'bg-primary text-primary-foreground hover:bg-primary/85'
            : 'border border-input bg-card hover:bg-accent'
        "
        @click="start(last)"
      >
        <ChessPiece v-if="last.trainer" piece="knight" color="white" class="size-10 rounded-md bg-board-dark" />
        <PlayerAvatar v-else :id="last.opponent" :name="friendName(last.opponent)" class="size-10" />
        <span class="min-w-0">
          <span class="block font-semibold wrap-break-word">{{ setupText(last) }}</span>
          <span class="mt-0.5 block text-sm" :class="!calm && 'text-muted-foreground'">{{ lastText }}</span>
        </span>
      </button>
      <component
        :is="e.kind === 'friend' && !friends.length ? RouterLink : 'button'"
        v-for="(e, i) in entries"
        :key="e.kind"
        v-bind="e.kind === 'friend' && !friends.length ? { to: '/friends' } : { type: 'button' }"
        class="flex min-w-0 items-center gap-4 rounded-lg p-3 text-left outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
        :class="[
          i ? '' : '@xl:col-span-2',
          !i && lead ? 'bg-primary text-primary-foreground hover:bg-primary/85' : 'bg-card hover:bg-accent',
        ]"
        @click="(e.kind !== 'friend' || friends.length) && emit('open', e.kind)"
      >
        <ChessPiece
          :piece="e.piece"
          :color="e.color"
          class="rounded-md"
          :class="[i ? 'size-12' : 'size-16', e.color === 'white' ? 'bg-board-dark' : 'bg-board-light']"
        />
        <span class="min-w-0">
          <span class="block font-semibold" :class="!i && 'text-lg tracking-tight'">{{ e.title }}</span>
          <span class="mt-0.5 block text-sm" :class="(i > 0 || !lead) && 'text-muted-foreground'">{{ e.text }}</span>
        </span>
      </component>
    </div>
  </div>
</template>
