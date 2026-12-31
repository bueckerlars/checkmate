import type { Key } from '@lichess-org/chessground/types'
import { Chess, type Move, type Square } from 'chess.js'
import { t } from './i18n'
import type { Color, Evaluation, Game, Player, Settings } from './types'

/** The board after some moves. */
export interface Position {
  fen: string
  turn: Color
  check: boolean
  /** The move that led here; not for the starting position. */
  move?: Move
}

const split = (uci: string) => ({ from: uci.slice(0, 2), to: uci.slice(2, 4), promotion: uci[4] })
export const uciOf = (move: Move) => move.from + move.to + (move.promotion ?? '')

const position = (chess: Chess, move?: Move): Position => ({
  fen: chess.fen(),
  turn: chess.turn() === 'w' ? 'white' : 'black',
  check: chess.inCheck(),
  move,
})

/** All positions of a game, from the starting position on. */
export function replay(moves: string[]) {
  const chess = new Chess()
  return [position(chess), ...moves.map((uci) => position(chess, chess.move(split(uci))))]
}

/** Who gives check to which king, and the king that won if it is mate. */
export function checkOf({ fen, check }: Position) {
  if (!check) return undefined
  const chess = new Chess(fen)
  const side = chess.turn()
  const enemy = side === 'w' ? 'b' : 'w'
  const king = chess.findPiece({ type: 'k', color: side })[0]!
  return {
    king,
    from: chess.attackers(king, enemy),
    winner: chess.isCheckmate() ? chess.findPiece({ type: 'k', color: enemy })[0]! : undefined,
  }
}

/** Where each piece can go. */
export function destinations(fen: string) {
  const dests = new Map<Key, Key[]>()
  for (const { from, to } of new Chess(fen).moves({ verbose: true })) dests.set(from, [...(dests.get(from) ?? []), to])
  return dests
}

export const isPromotion = (fen: string, from: string, to: string) =>
  new Chess(fen).moves({ square: from as Square, verbose: true }).some((m) => m.to === to && m.promotion)

/** Reads a move as people write it, such as Nf3 or e2e4. Empty if it is impossible. */
export function readMove(fen: string, text: string) {
  try {
    const chess = new Chess(fen)
    return uciOf(/^[a-h][1-8][a-h][1-8][qrbn]?$/.test(text) ? chess.move(split(text)) : chess.move(text))
  } catch {
    return ''
  }
}

export function sanOf(fen: string, uci: string) {
  return new Chess(fen).move(split(uci)).san
}

/** “12. Nf3” or “12… Nf6”. */
export function moveLabel(position: Position, ply: number) {
  return `${Math.ceil(ply / 2)}${ply % 2 ? '.' : '…'} ${position.move?.san ?? ''}`
}

/** White's chance to win from 0 to 1, as on the server. */
export function whiteChance({ cp, mate }: Evaluation) {
  if (mate) return mate > 0 ? 1 : 0
  return 1 / (1 + Math.exp(-0.00368208 * cp))
}

export function evaluationText({ cp, mate }: Evaluation, over = false) {
  if (over && mate) return '#'
  if (mate) return `${mate < 0 ? '-' : ''}M${Math.abs(mate)}`
  return (cp > 0 ? '+' : '') + (cp / 100).toFixed(1)
}

export const other = (color: Color): Color => (color === 'white' ? 'black' : 'white')

export const turnOf = (game: Game): Color => (game.moves.length % 2 ? 'black' : 'white')

export const myTurn = (game: Game) => !game.result && turnOf(game) === game.me

export function playerName(game: Game, player: Player) {
  if (player.deleted) return t('deletedUser')
  return player.id ? player.name : `Stockfish ${game.engine_elo}`
}

/** The opponent, or Black for those who only look. */
export const opponentOf = (game: Game) => (game.me === 'black' ? game.white : game.black)

export function controlText({ initial, increment }: Pick<Settings, 'initial' | 'increment'>) {
  return initial ? `${initial / 60}+${increment}` : t('noLimit')
}

/** The time control and what the game counts for. */
export const gameText = (game: Game) =>
  `${controlText(game)}, ${t(game.trainer ? 'trainer' : game.rated ? 'rated' : 'unrated')}`

/** How a game ended, in the words of whoever looks at it. */
export function resultText(game: Game) {
  if (game.result === '*') return t('isAborted')
  if (game.result === '1/2-1/2') return t('isDraw')
  const winner = game.result === '1-0' ? 'white' : 'black'
  if (!game.me) return t('wins', playerName(game, game[winner]))
  return t(winner === game.me ? 'youWon' : 'youLost')
}
