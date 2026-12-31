import { computed, onBeforeUnmount, ref, shallowRef, watch } from 'vue'
import { api, ApiError } from '@/lib/api'
import { useLoad } from '@/lib/busy'
import { replay, turnOf } from '@/lib/chess'
import { onGame, openGame } from '@/lib/live'
import type { Analysis, Game } from '@/lib/types'

/** One game that stays up to date, with my last move on the board before the server has answered. */
export function useGame(id: number) {
  const game = shallowRef<Game>()
  const missing = ref(false)
  const sent = ref<{ move: string; ply: number }>()
  /** When the clocks of `game` were right. */
  const loadedAt = ref(0)

  const [failed, load] = useLoad(async () => {
    try {
      game.value = await api<Game>('GET', `/games/${id}`)
      loadedAt.value = performance.now()
      if (sent.value && game.value.moves.length > sent.value.ply) sent.value = undefined
    } catch (error) {
      if (!(error instanceof ApiError) || error.message !== 'not_found') throw error
      missing.value = true
    }
  })

  const moves = computed(() => {
    if (!game.value) return []
    return sent.value ? [...game.value.moves, sent.value.move] : game.value.moves
  })
  const positions = computed(() => replay(moves.value, game.value?.start))

  async function play(move: string) {
    const ply = game.value!.moves.length
    sent.value = { move, ply }
    try {
      await api('POST', `/games/${id}/moves`, { move, ply })
    } catch (error) {
      sent.value = undefined
      throw error
    } finally {
      await load()
    }
  }
  async function act(method: string, path: string, body?: unknown) {
    try {
      return await api<{ game?: number } | null>(method, `/games/${id}${path}`, body)
    } finally {
      await load()
    }
  }

  // The server ends the game when time is up. The clocks here only count down until it says so.
  const now = ref(performance.now())
  const timer = setInterval(() => (now.value = performance.now()), 100)
  const clocks = computed(() => {
    const g = game.value
    if (!g?.initial) return undefined
    // Whoever has just moved here no longer waits for the network.
    const running = !g.result && g.moves.length >= 2 && !sent.value ? turnOf(g) : ''
    const left = (side: 'white' | 'black') =>
      Math.max(g[side].ms - (side === running ? now.value - loadedAt.value : 0), 0)
    return { white: left('white'), black: left('black') }
  })

  // A finished game may still be waiting for its analysis. The trainer needs it after every move.
  const analysis = shallowRef<Analysis>()
  let wait: ReturnType<typeof setTimeout> | undefined
  let request = 0
  async function loadAnalysis() {
    clearTimeout(wait)
    const current = ++request
    let complete = false
    try {
      const loaded = await api<Analysis>('GET', `/games/${id}/analysis`)
      if (current !== request) return // there is a newer one
      analysis.value = loaded
      complete = loaded.evaluations.length >= loaded.total
    } catch (error) {
      console.error(error) // tries again below
    }
    if (!stopped && current === request && !complete) wait = setTimeout(loadAnalysis, game.value?.result ? 2000 : 400)
  }
  watch(
    () => [game.value?.result, game.value?.moves.join(' ')] as const,
    ([result, now = ''], [, before = '']) => {
      const known = analysis.value
      if (known && !now.startsWith(before)) {
        // Something was taken back. What was said about it must not appear next to the new move.
        const [old, current] = [before.split(' '), now.split(' ')]
        const same = old.findIndex((move, i) => move !== current[i])
        analysis.value = { ...known, evaluations: known.evaluations.slice(0, same + 1), marks: known.marks.slice(0, same) } // prettier-ignore
      }
      if (game.value?.reason === 'aborted') {
        request++
        clearTimeout(wait)
      } else if (result || game.value?.trainer) void loadAnalysis()
    },
  )

  let stopped = false
  openGame.value = id
  const stop = onGame((changed) => {
    if (!changed || changed === id) void load().catch(console.error) // the next change tries again
  })
  onBeforeUnmount(() => {
    stopped = true
    stop()
    clearInterval(timer)
    clearTimeout(wait)
    if (openGame.value === id) openGame.value = 0
  })

  return { game, missing, failed, load, moves, positions, clocks, analysis, play, act }
}
