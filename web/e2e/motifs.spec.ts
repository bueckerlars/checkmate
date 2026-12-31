import { expect, test } from '@playwright/test'
import { Chess } from 'chess.js'
import { whyGood } from '../src/lib/motifs'

const cases: [name: string, fen: string, move: string, arrows: string[]][] = [
  ['mate', '6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1', 'Ra8', ['a8g8']],
  ['fork', 'r3k3/8/8/3N4/8/8/8/4K3 w - - 0 1', 'Nc7', ['c7a8', 'c7e8']],
  ['pin', '4k3/8/2n5/3p4/8/8/8/4KB2 w - - 0 1', 'Bb5', ['b5e8', 'c6']],
  ['skewer', '8/8/8/3k3q/8/8/8/R5K1 w - - 0 1', 'Ra5', ['a5h5', 'd5']],
  ['discovered', '4q1k1/8/8/8/4N3/8/8/4R1K1 w - - 0 1', 'Nc3', ['e1e8', 'e4c3']],
  ['win', '4k3/8/8/3r4/8/2N5/8/4K3 w - - 0 1', 'Nxd5', ['c3d5']],
  ['threat', '4k3/8/8/3r4/8/8/4N3/4K3 w - - 0 1', 'Nc3', ['c3d5']],
  ['defence', '4k3/8/8/3r4/8/3N4/8/4K3 w - - 0 1', 'Ke2', ['d5d3']],
]
for (const [kind, fen, san, arrows] of cases)
  test(`why a move is good: ${kind}`, () => {
    const why = whyGood(new Chess(fen).move(san))
    expect(why?.kind).toBe(kind)
    expect(why?.shapes.map((s) => s.orig + (s.dest ?? '')).sort()).toEqual([...arrows].sort())
  })
