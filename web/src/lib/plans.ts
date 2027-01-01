import type { Key } from '@lichess-org/chessground/types'
import { Chess, type Square } from 'chess.js'

/** The same board with this side to move. */
function withTurn(fen: string, side: string) {
  const fields = fen.split(' ')
  if (fields[1] !== side) [fields[1], fields[3]] = [side, '-'] // en passant belongs to the other side
  return new Chess(fields.join(' '))
}

/** Every move of the piece on a square, whoever's turn it is. */
function movesFrom(fen: string, from: Square) {
  const piece = new Chess(fen).get(from)
  if (!piece) return []
  // With the turn swapped a king can be in check and would be captured.
  return withTurn(fen, piece.color).moves({ square: from, verbose: true }).filter((m) => m.captured !== 'k') // prettier-ignore
}

/** Where an arrow from a square may end: after any of the planned moves, in the order they were drawn. */
export function planTargets(fen: string, plan: { from: string; to: string }[], from: string) {
  let boards = [fen]
  for (const step of plan) {
    const played = boards.flatMap((board) => movesFrom(board, step.from as Square).find((m) => m.to === step.to && (m.promotion ?? 'q') === 'q')?.after ?? []) // prettier-ignore
    // shortcut: looks at 64 combinations, the longest lines first; raise it if plans of 7 or more arrows miss moves.
    boards = [...new Set([...[...played, ...boards].slice(0, 63), fen])]
  }
  return new Set(boards.flatMap((board) => movesFrom(board, from as Square).map((m): Key => m.to)))
}
