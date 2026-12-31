import { expect, test } from '@playwright/test'
import { threatsOf } from '../src/lib/threats'

const cases: [name: string, side: 'white' | 'black', fen: string, threats: string[]][] = [
  ['nothing at the start', 'black', 'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1', []],
  ['mate', 'white', 'r1bqkbnr/pppp1ppp/2n5/4p2Q/2B1P3/8/PPPP1PPP/RNB1K1NR b KQkq - 3 3', ['Qxf7#']],
  ['a piece that nobody defends', 'black', '4k3/8/8/3r4/8/3N4/8/4K3 w - - 0 1', ['Rxd3']],
  ['not a defended one', 'black', '4k3/8/8/3r4/8/3N4/4P3/4K3 w - - 0 1', []],
  ['a defended one with a cheaper piece', 'black', '4k3/8/8/8/2p5/3N4/4P3/4K3 w - - 0 1', ['cxd3']],
  ['a promotion', 'black', '4k3/8/8/8/8/8/p7/4K3 w - - 0 1', ['a1=Q+']],
  ['nothing during a check', 'black', '4k3/8/8/8/8/3N4/3r4/r3K3 w - - 0 1', []],
  ['on its own turn', 'black', '4k3/8/8/3r4/8/3N4/8/4K3 b - - 0 1', ['Rxd3']],
]
for (const [name, side, fen, threats] of cases)
  test(`threats: ${name}`, () => {
    expect(threatsOf(side, fen).map((m) => m.san)).toEqual(threats)
  })
