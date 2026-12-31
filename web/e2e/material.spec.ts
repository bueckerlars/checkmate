import { expect, test } from '@playwright/test'
import { Chess } from 'chess.js'
import { materialOf } from '../src/lib/material'

const cases: [name: string, moves: string, white: string, black: string, lead: number][] = [
  ['nothing at the start', '', '', '', 0],
  ['a trade', 'e2e4 d7d5 e4d5 d8d5', 'p', 'p', 0],
  ['cheap pieces first', 'e2e4 d7d5 e4d5 d8d5 b1c3 a7a6 c3d5 a6a5 d5c7 e8d8 c7a8', 'pprq', 'p', 15],
  ['en passant', 'e2e4 a7a6 e4e5 d7d5 e5d6', 'p', '', 1],
  ['a promotion', 'a2a4 b7b5 a4b5 a7a6 b5a6 c8b7 a6b7 h7h6 b7a8n', 'ppbr', '', 12],
  ['a promoted piece that is lost', 'a2a4 b7b5 a4b5 a7a6 b5a6 h7h6 a6a7 h6h5 a7b8q a8b8', 'ppn', 'q', 4],
]
for (const [name, moves, white, black, lead] of cases)
  test(`material: ${name}`, () => {
    const chess = new Chess()
    const played = moves.split(' ').filter(Boolean).map((move) => ({ move: chess.move(move), fen: chess.fen() })) // prettier-ignore
    const found = materialOf([{ fen: new Chess().fen() }, ...played])
    expect([found.captured.white.join(''), found.captured.black.join(''), found.lead]).toEqual([white, black, lead])
  })
