import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import { computed, type Ref, ref, shallowRef, watch } from 'vue'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { replay, uciOf, type Position } from '@/lib/chess'
import { whyGood } from '@/lib/motifs'
import type { Analysis, Color } from '@/lib/types'
import { isBad } from './marks'

const PACE = 1600 // milliseconds per move of a better line

/** What should have been played: the game up to `from`, then the best moves. */
interface Line {
  from: number
  positions: Position[]
}

/** Leads from one highlight of a finished game to the next. */
export function useReview(
  id: number,
  moves: Ref<string[]>,
  positions: Ref<Position[]>,
  analysis: Ref<Analysis | undefined>,
  ply: Ref<number>,
  me: Ref<Color | undefined>,
) {
  const on = ref(false)
  /** A better line goes on by itself. */
  const playing = ref(false)
  const line = shallowRef<Line>()
  const lineAt = ref(0)
  /** Moves on the board, in the game or in the line. */
  const at = computed(() => (line.value ? lineAt.value : ply.value))

  /** Only of my moves, or of all if I did not play. */
  const marks = computed(() =>
    analysis.value?.marks.map((mark, i) => (me.value && me.value !== (i % 2 ? 'black' : 'white') ? undefined : mark)),
  )

  /** The best moves and worst mistakes. The best move is often an ordinary one, so it must also be striking. */
  const highlights = computed(() =>
    (on.value ? (marks.value ?? []) : []).flatMap((mark, i) => {
      const worthIt =
        mark === 'brilliant' ||
        mark === 'great' ||
        mark === 'mistake' ||
        mark === 'blunder' ||
        (mark === 'best' && !!whyGood(positions.value[i + 1]!.move!, true))
      return mark && worthIt ? [{ ply: i + 1, mark }] : []
    }),
  )
  const upcoming = computed(() => highlights.value.find((h) => h.ply > ply.value)?.ply)

  /** Why the move on the board was good, or the first move of the line. */
  const why = computed(() => {
    if (!on.value) return undefined
    if (line.value) {
      return lineAt.value > line.value.from ? whyGood(line.value.positions[line.value.from + 1]!.move!) : undefined
    }
    const highlight = highlights.value.find((h) => h.ply === ply.value)
    return highlight && !isBad(highlight.mark) ? whyGood(positions.value[ply.value]!.move!) : undefined
  })
  const shapes = computed<DrawShape[]>(() => {
    if (line.value && lineAt.value === line.value.from) {
      const best = uciOf(line.value.positions[lineAt.value + 1]!.move!)
      return [{ orig: best.slice(0, 2) as Key, dest: best.slice(2, 4) as Key, brush: 'blue' }]
    }
    // Arrows fit only the position they were made for.
    return line.value && lineAt.value > line.value.from + 1 ? [] : (why.value?.shapes ?? [])
  })
  function play() {
    playing.value = true
    advance()
  }
  function advance() {
    const end = line.value!.positions.length - 1
    if (lineAt.value < end) lineAt.value++
    if (lineAt.value === end) playing.value = false
  }
  watch([playing, lineAt], (_now, _before, onCleanup) => {
    if (!playing.value) return
    const timer = setTimeout(advance, PACE)
    onCleanup(() => clearTimeout(timer))
  })

  function leaveLine() {
    playing.value = false
    line.value = undefined
  }
  /** To the next highlight, if there is one. */
  function next() {
    leaveLine()
    if (upcoming.value) ply.value = upcoming.value
  }
  function start() {
    on.value = true
    ply.value = 0
    next()
  }
  function stop() {
    leaveLine()
    on.value = false
  }
  function again() {
    lineAt.value = line.value!.from
    playing.value = true
  }
  const [loading, showBest] = useBusy(async () => {
    const from = ply.value - 1
    const answer = await api<{ moves: string[] }>('GET', `/games/${id}/line?ply=${from}`)
    if (!on.value || ply.value !== from + 1) return // no longer there
    lineAt.value = from
    line.value = { from, positions: replay([...moves.value.slice(0, from), ...answer.moves]) }
  })

  /** Steps by hand, which stops the line. */
  const step = computed({
    get: () => at.value,
    set: (to) => {
      playing.value = false
      if (line.value) lineAt.value = to
      else ply.value = to
    },
  })
  /** A move of the real game, picked from the list. */
  const chosen = computed({
    get: () => ply.value,
    set: (to) => {
      leaveLine()
      ply.value = to
    },
  })

  return {
    on,
    playing,
    line,
    at,
    marks,
    highlights,
    upcoming,
    why,
    shapes,
    step,
    chosen,
    loading,
    start,
    stop,
    next,
    play,
    again,
    showBest,
  }
}
