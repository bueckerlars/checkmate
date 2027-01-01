import { expect, test } from '@playwright/test'
import { DEFAULT_POSITION } from 'chess.js'
import { planTargets } from '../src/lib/plans'

const cases: [name: string, fen: string, plan: string[], from: string, targets: string[]][] = [
  ['only legal moves', DEFAULT_POSITION, [], 'd2', ['d3', 'd4']],
  ['nothing through other pieces', DEFAULT_POSITION, [], 'c1', []],
  ['nothing from an empty square', DEFAULT_POSITION, [], 'e4', []],
  ['the other side too', DEFAULT_POSITION, [], 'g8', ['f6', 'h6']],
  ['opened by a planned move', DEFAULT_POSITION, ['d2d4'], 'c1', ['d2', 'e3', 'f4', 'g5', 'h6']],
  ['on from a planned move', DEFAULT_POSITION, ['e2e4', 'e4e5'], 'e5', ['e6']],
  ['on from the second idea', DEFAULT_POSITION, ['g1f3', 'g1h3'], 'h3', ['f4', 'g1', 'g5']],
  [
    'a long plan',
    DEFAULT_POSITION,
    ['a2a3', 'b2b3', 'c2c3', 'd2d3', 'e2e3', 'f2f3', 'g2g3', 'h2h3', 'e1e2'],
    'e2',
    ['d2', 'd3', 'e1', 'e3', 'e4', 'f2', 'f3'],
  ],
  ['a pinned piece', '4r1k1/8/8/8/8/8/4N3/4K3 w - - 0 1', [], 'e2', []],
  ['castling', '4k3/8/8/8/8/8/3PPP2/3QK2R w K - 0 1', [], 'e1', ['f1', 'g1']],
  ['a queen after promotion', '8/P7/8/8/8/8/8/K1k5 w - - 0 1', ['a7a8'], 'a8', ['a2', 'a3', 'a4', 'a5', 'a6', 'a7', 'b7', 'b8', 'c6', 'c8', 'd5', 'd8', 'e4', 'e8', 'f3', 'f8', 'g2', 'g8', 'h1', 'h8']], // prettier-ignore
  ['a king is never captured', '4k3/8/8/8/8/8/4r3/4K3 w - - 0 1', [], 'e2', ['a2', 'b2', 'c2', 'd2', 'e3', 'e4', 'e5', 'e6', 'e7', 'f2', 'g2', 'h2']], // prettier-ignore
]
for (const [name, fen, plan, from, targets] of cases)
  test(`arrows: ${name}`, () => {
    const steps = plan.map((uci) => ({ from: uci.slice(0, 2), to: uci.slice(2) }))
    expect([...planTargets(fen, steps, from)].sort()).toEqual(targets)
  })
