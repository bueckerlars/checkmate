import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import { computed, type Ref, ref, shallowRef, watch } from 'vue'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { replay, uciOf, type Position } from '@/lib/chess'
import { whyGood } from '@/lib/motifs'
import type { Analysis } from '@/lib/types'

const PACE = 1100 // milliseconds per move
const LINE_PACE = 1600 // there is more to understand

/** What should have been played: the game up to `from`, then the best moves. */
interface Line {
  from: number
  positions: Position[]
}

/** Plays a finished game from the start and stops where something happened. */
export function useReview(
  id: number,
  moves: Ref<string[]>,
  positions: Ref<Position[]>,
  analysis: Ref<Analysis | undefined>,
  ply: Ref<number>,
) {
  const on = ref(false)
  const playing = ref(false)
  const line = shallowRef<Line>()
  const lineAt = ref(0)
  /** Moves on the board, in the game or in the line. */
  const at = computed(() => (line.value ? lineAt.value : ply.value))

  /** Why the move on the board was good, or the first move of the line. */
  const why = computed(() => {
    if (!on.value) return undefined
    if (line.value) {
      return lineAt.value > line.value.from ? whyGood(line.value.positions[line.value.from + 1]!.move!) : undefined
    }
    const mark = analysis.value?.marks[ply.value - 1]
    const move = positions.value[ply.value]?.move
    if (!move || (mark !== 'brilliant' && mark !== 'great' && mark !== 'best')) return undefined
    const found = whyGood(move)
    // The best move is often an ordinary one.
    return mark !== 'best' || found?.kind === 'mate' || found?.kind === 'fork' ? found : undefined
  })
  const shapes = computed<DrawShape[]>(() => {
    if (line.value && lineAt.value === line.value.from) {
      const best = uciOf(line.value.positions[lineAt.value + 1]!.move!)
      return [{ orig: best.slice(0, 2) as Key, dest: best.slice(2, 4) as Key, brush: 'blue' }]
    }
    // Arrows fit only the position they were made for.
    return line.value && lineAt.value > line.value.from + 1 ? [] : (why.value?.shapes ?? [])
  })
  const isHighlight = () => {
    const mark = analysis.value!.marks[ply.value - 1]
    return mark === 'brilliant' || mark === 'great' || mark === 'mistake' || mark === 'blunder' || !!why.value
  }

  function next() {
    if (line.value) {
      if (lineAt.value < line.value.positions.length - 1) lineAt.value++
      if (lineAt.value === line.value.positions.length - 1) playing.value = false
      return
    }
    if (ply.value < positions.value.length - 1) {
      if (analysis.value!.marks.length <= ply.value) return // goes on when the engine has judged the move
      ply.value++
    }
    if (ply.value === positions.value.length - 1 || isHighlight()) playing.value = false
  }
  watch([playing, at, line, analysis], (_now, _before, onCleanup) => {
    if (!playing.value) return
    const timer = setTimeout(next, line.value ? LINE_PACE : PACE)
    onCleanup(() => clearTimeout(timer))
  })

  function leaveLine() {
    line.value = undefined
  }
  function start() {
    leaveLine()
    ply.value = 0
    on.value = true
    playing.value = true
  }
  function stop() {
    leaveLine()
    on.value = false
    playing.value = false
  }
  function go() {
    playing.value = true
    next()
  }
  /** Back to what was really played. */
  function understood() {
    leaveLine()
    if (ply.value < positions.value.length - 1) go()
  }
  function again() {
    lineAt.value = line.value!.from
    playing.value = true
  }
  const [loading, showBest] = useBusy(async () => {
    playing.value = false
    const from = ply.value - 1
    const answer = await api<{ moves: string[] }>('GET', `/games/${id}/line?ply=${from}`)
    if (!on.value || playing.value || ply.value !== from + 1) return // no longer there
    lineAt.value = from
    line.value = { from, positions: replay([...moves.value.slice(0, from), ...answer.moves]) }
  })

  /** Steps by hand, which stops the show. */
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
      playing.value = false
      leaveLine()
      ply.value = to
    },
  })

  return { on, playing, line, at, why, shapes, step, chosen, loading, start, stop, go, again, understood, showBest }
}
