import { StorageSerializers, useLocalStorage } from '@vueuse/core'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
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

/** `started` runs before the game opens. */
export function useNewGame(started?: () => void) {
  const router = useRouter()
  return useBusy(async ({ opponent, elo, trainer, ...settings }: Setup) => {
    const name = friendName(opponent)
    const answer = opponent
      ? await api('POST', '/challenges', { user: opponent, ...settings })
      : await api<{ game: number }>('POST', '/games', { elo, trainer, ...settings })
    lastSetup.value = { opponent, elo, trainer, ...settings }
    started?.()
    if (opponent) toast.success(t('challengeSent', name))
    else await router.push(`/games/${answer!.game}`)
  })
}
