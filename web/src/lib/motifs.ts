import type { DrawShape } from '@lichess-org/chessground/draw'
import { Chess, type Move, type PieceSymbol, type Square } from 'chess.js'
import { values } from './material'
import { gain, threatsOf } from './threats'

type Target = { square: Square; type: PieceSymbol }
/** Why a move is good, with the arrows that show it. */
export type Why = { shapes: DrawShape[] } & (
  | { kind: 'mate' }
  | { kind: 'fork' | 'discovered' | 'pin' | 'skewer' | 'win'; targets: Target[] }
  | { kind: 'threat' | 'defence'; moves: string[] }
)

const price = (type: PieceSymbol) => (type === 'k' ? 100 : values[type])
const arrow = (orig: Square, dest: Square, brush = 'green'): DrawShape => ({ orig, dest, brush })

/**
 * The most striking reason why a good move is good, if there is a simple one.
 * `striking` finds only mate and forks, which is quick enough for all moves of a game.
 * shortcut: looks at the board after the move only, not at pinned attackers or longer plans. Ask Stockfish for its line for those.
 */
export function whyGood(move: Move, striking = false): Why | undefined {
  const { from, to, color: us } = move
  const them = us === 'w' ? 'b' : 'w'
  const before = new Chess(move.before)
  const board = new Chess(move.after)
  const type = move.promotion ?? move.piece
  const targets = board
    .board()
    .flat()
    .filter((p) => !!p)
    .filter((p) => p.color === them && price(p.type) >= 3)

  if (board.isCheckmate()) {
    const king = targets.find((p) => p.type === 'k')!.square
    return { kind: 'mate', shapes: board.attackers(king, us).map((square) => arrow(square, king)) }
  }

  /** Whether a piece would like to capture there. */
  const worth = (p: Target, by: PieceSymbol) => price(p.type) > price(by) || !board.attackers(p.square, them).length
  const reaches = (p: Target, on = board) => on.attackers(p.square, us).includes(to)

  const attacked = targets.filter((p) => reaches(p) && worth(p, type))
  if (attacked.length > 1) return { kind: 'fork', targets: attacked, shapes: attacked.map((p) => arrow(to, p.square)) }

  if (striking) return undefined

  if (!move.isKingsideCastle() && !move.isQueensideCastle())
    for (const p of targets) {
      const known = before.attackers(p.square, us)
      const opened = board
        .attackers(p.square, us)
        .find((square) => square !== to && !known.includes(square) && worth(p, board.get(square)!.type))
      if (opened)
        return { kind: 'discovered', targets: [p], shapes: [arrow(opened, p.square), arrow(from, to, 'blue')] }
    }

  for (const front of targets.filter((p) => reaches(p))) {
    const through = new Chess(move.after)
    through.remove(front.square)
    const behind = targets.find((p) => p !== front && !reaches(p) && reaches(p, through) && worth(p, type))
    if (!behind) continue
    const pin = price(behind.type) > price(front.type)
    if (!pin && !worth(front, type)) continue
    return {
      kind: pin ? 'pin' : 'skewer',
      targets: [front, behind],
      shapes: [arrow(to, behind.square), { orig: front.square, brush: 'green' }],
    }
  }

  if (move.captured && gain(move) > 0)
    return { kind: 'win', targets: [{ square: to, type: move.captured }], shapes: [arrow(from, to)] }

  /** What a side threatens in one position but not in the other. */
  const only = (side: 'w' | 'b', here: string, there: string) => {
    const name = side === 'w' ? 'white' : 'black'
    const others = threatsOf(name, there, Infinity).map((m) => m.from + m.to)
    return threatsOf(name, here, Infinity).filter((m) => !others.includes(m.from + m.to)).slice(0, 2) // prettier-ignore
  }
  const threats = only(us, move.after, move.before)
  if (threats.length)
    return { kind: 'threat', moves: threats.map((m) => m.san), shapes: threats.map((m) => arrow(m.from, m.to)) }
  const prevented = board.inCheck() ? [] : only(them, move.before, move.after) // a check only delays them
  if (prevented.length)
    return { kind: 'defence', moves: prevented.map((m) => m.san), shapes: prevented.map((m) => arrow(m.from, m.to, 'red')) } // prettier-ignore
}
