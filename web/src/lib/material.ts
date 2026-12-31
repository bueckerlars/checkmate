import type { Move } from 'chess.js'
import type { Color } from './types'

/** In pawns. */
export const values = { p: 1, n: 3, b: 3, r: 5, q: 9, k: 0 }
export type Piece = 'p' | 'n' | 'b' | 'r' | 'q'

/** What each side has captured after some moves, cheap pieces first, and how many pawns White is ahead on the board. */
export function materialOf(positions: { fen: string; move?: Move }[]) {
  // Counted from the moves, because a pawn that became a queen looks like a captured pawn on the board.
  const captured: Record<Color, Piece[]> = { white: [], black: [] }
  for (const { move } of positions)
    if (move?.captured) captured[move.color === 'w' ? 'white' : 'black'].push(move.captured as Piece)
  for (const pieces of Object.values(captured)) pieces.sort((a, b) => 'pnbrq'.indexOf(a) - 'pnbrq'.indexOf(b))

  let lead = 0
  for (const letter of positions.at(-1)!.fen.split(' ')[0]!) {
    const value = values[letter.toLowerCase() as keyof typeof values] ?? 0 // also slashes and numbers
    lead += letter === letter.toLowerCase() ? -value : value
  }
  return { captured, lead }
}
