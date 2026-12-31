import { StorageSerializers, useLocalStorage } from '@vueuse/core'
import { computed } from 'vue'
import { api } from '@/lib/api'
import { controlText } from '@/lib/chess'
import { t } from '@/lib/i18n'
import { lobby } from '@/lib/live'
import type { Settings } from '@/lib/types'

/** Everything it takes to start a game or to send a challenge. */
export interface Setup extends Settings {
  /** The id of a friend, or 0 for Stockfish. */
  opponent: number
  elo: number
  trainer: boolean
  /** The first position as FEN, only against Stockfish. */
  start?: string
}

/** What was really started last, unlike the form, which also keeps what was only tried out. */
export const lastSetup = useLocalStorage<Setup | null>('last-game', null, { serializer: StorageSerializers.object })

export const friends = computed(() => lobby.value?.friends.filter((f) => f.state === 'friend') ?? [])
export const friendName = (id: number) => friends.value.find((f) => f.id === id)?.username ?? ''

/** Such as “Stockfish 1400, 10+0”. */
export function setupText(s: Setup) {
  const who = s.opponent ? t('challengeName', friendName(s.opponent)) : `${t(s.trainer ? 'coach' : 'engine')} ${s.elo}`
  return `${who}, ${controlText(s)}`
}

/** Starts a game against Stockfish and returns its id, or sends a challenge. */
export async function startGame({ opponent, elo, trainer, start, ...settings }: Setup) {
  const answer = opponent
    ? await api('POST', '/challenges', { user: opponent, ...settings })
    : await api<{ game: number }>('POST', '/games', { elo, trainer, start, ...settings })
  // “Like last time” would not say that it begins in the middle of a game.
  if (!start) lastSetup.value = { opponent, elo, trainer, ...settings }
  return (answer as { game: number } | undefined | null)?.game
}
