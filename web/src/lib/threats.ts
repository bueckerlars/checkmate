import { Chess, type Move } from 'chess.js'

const values = { p: 1, n: 3, b: 3, r: 5, q: 9, k: 0 }

/** What a move wins in pawns if both sides then keep capturing on its square with their cheapest piece. */
function gain(move: Move): number {
  const won = (move.captured ? values[move.captured] : 0) + (move.promotion ? values[move.promotion] - 1 : 0)
  const replies = new Chess(move.after).moves({ verbose: true }).filter((m) => m.to === move.to)
  if (!replies.length) return won
  const reply = replies.reduce((a, b) => (values[b.piece] < values[a.piece] ? b : a))
  return won - Math.max(gain(reply), 0)
}

/**
 * What a side would like to play if it were its turn: mate, or a move that wins material at once. The worst come first.
 * shortcut: sees no forks, pins or longer plans. Ask Stockfish with the turn passed on once that is needed.
 */
export function threatsOf(side: 'white' | 'black', fen: string, most = 3): Move[] {
  const turn = side === 'white' ? 'w' : 'b'
  const parts = fen.split(' ')
  if (parts[1] !== turn) {
    if (new Chess(fen).inCheck()) return [] // that threat is on the board already
    parts[1] = turn
    parts[3] = '-' // nobody has just moved a pawn past this side
  }
  const best = new Map<string, { move: Move; gain: number }>() // one for each target
  for (const move of new Chess(parts.join(' ')).moves({ verbose: true })) {
    const mate = move.san.endsWith('#')
    if (!mate && !move.captured && !move.promotion) continue
    const won = mate ? 100 : gain(move)
    if (won > (best.get(move.to)?.gain ?? 0)) best.set(move.to, { move, gain: won })
  }
  return [...best.values()]
    .sort((a, b) => b.gain - a.gain)
    .slice(0, most)
    .map((t) => t.move)
}
