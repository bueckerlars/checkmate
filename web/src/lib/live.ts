import { useDocumentVisibility } from '@vueuse/core'
import { ref, shallowRef, watch } from 'vue'
import { api } from './api'
import { session } from './session'
import type { Lobby } from './types'

// The server only says what has changed. Everything is loaded again after a lost connection, so no
// change can get lost.

/** Running games, challenges and friends, always up to date. Empty until it is loaded. */
export const lobby = shallowRef<Lobby>()

/** The game on the screen, or 0. The server sends no notifications for it. */
export const openGame = ref(0)

const gameListeners = new Set<(id: number) => void>()
/** Calls back when a game may have changed, with 0 for any. Returns how to stop it. */
export function onGame(listener: (id: number) => void) {
  gameListeners.add(listener)
  return () => gameListeners.delete(listener)
}

/** The last challenge of mine that was accepted. */
export const startedGame = ref(0)

let loading: Promise<void> | undefined
let again = false
export function loadLobby(): Promise<void> {
  again = true
  return (loading ??= (async () => {
    while (again) {
      again = false
      lobby.value = await api<Lobby>('GET', '/lobby')
    }
  })().finally(() => (loading = undefined)))
}
const refresh = () => void loadLobby().catch(console.error) // the next change or connection tries again

let source: EventSource | undefined
let retry: ReturnType<typeof setTimeout> | undefined

function connect(game: number) {
  source?.close()
  clearTimeout(retry)
  source = undefined
  if (!session.user) return
  const current = (source = new EventSource(`/api/events${game ? `?game=${game}` : ''}`))
  current.onopen = () => {
    refresh()
    gameListeners.forEach((listener) => listener(0))
  }
  current.onmessage = (message) => {
    const event: { kind: string; game?: number } = JSON.parse(message.data)
    if (event.kind === 'lobby') refresh()
    if (event.kind === 'game') gameListeners.forEach((listener) => listener(event.game!))
    if (event.kind === 'started') startedGame.value = event.game!
  }
  current.onerror = () => {
    // Browsers only try again by themselves if the connection broke, not after an error of a proxy.
    if (current.readyState !== EventSource.CLOSED || current !== source) return
    retry = setTimeout(() => connect(shown()), 5000)
  }
}

// Whoever looks at something else wants to be notified.
const visibility = useDocumentVisibility()
const shown = () => (visibility.value === 'visible' ? openGame.value : 0)

/** Call once. */
export function followChanges() {
  watch(
    [() => session.user?.id, shown],
    ([user], before) => {
      if (user !== before[0]) lobby.value = undefined
      connect(shown())
    },
    { immediate: true },
  )
}
