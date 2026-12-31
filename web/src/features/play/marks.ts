import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import { checkOf, type Position } from '@/lib/chess'
import type { Color, Mark } from '@/lib/types'

// Drawn on 24 x 24, like the other icons.
const dot = '<circle cx="12" cy="17.6" r="1.7" fill="#fff" stroke="none"/>'
const exclamation = `<path d="M12 6v7"/>${dot}`
const question = `<path d="M9.2 8.6a2.9 2.9 0 1 1 4.4 2.5c-1 .6-1.6 1.2-1.6 2.3"/>${dot}`
const pair = (left: string, right: string) =>
  `<g transform="translate(-3.7 0)">${left}</g><g transform="translate(3.7 0)">${right}</g>`

const looks: Record<Mark, { color: string; drawing: string }> = {
  brilliant: { color: '#129a8c', drawing: pair(exclamation, exclamation) },
  great: { color: '#4179b5', drawing: exclamation },
  best: {
    color: '#5b8f2a',
    drawing:
      '<path fill="#fff" stroke="none" d="m12 4.6 2.2 4.7 5.1.7-3.7 3.6.9 5.1L12 16.2l-4.5 2.5.9-5.1L4.7 10l5.1-.7z"/>',
  },
  good: {
    color: '#5b8f2a',
    drawing:
      '<path fill="#fff" stroke="none" d="M10 10.6 12.3 5.300c1.300 0 2.200 1 1.900 2.400l-.5 2.300h3.600c1 0 1.700.9 1.400 1.900l-1.300 4.700c-.2.700-.8 1.200-1.500 1.200H10zM5.800 10.600h2.900v7.200H5.800z"/>',
  },
  inaccuracy: { color: '#c18a00', drawing: pair(question, exclamation) },
  mistake: { color: '#d9691a', drawing: question },
  blunder: { color: '#cc2f2f', drawing: pair(question, question) },
}

const badge = ({ color, drawing }: { color: string; drawing: string }) =>
  `<circle cx="12" cy="12" r="12" fill="${color}"/><g fill="none" stroke="#fff" stroke-width="2.8" stroke-linecap="round">${drawing}</g>`

export const markColor = (mark: Mark) => looks[mark].color
export const markImage = (mark: Mark) =>
  `data:image/svg+xml,${encodeURIComponent(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">${badge(looks[mark])}</svg>`)}`

/** The badge in the corner of a square, on top of the piece. */
const shape = (square: string, name: string, look: { color: string; drawing: string }): DrawShape => ({
  orig: square as Key,
  customSvg: { html: `<g transform="translate(60 2) scale(1.6)" data-mark="${name}">${badge(look)}</g>` },
})
export const markShape = (square: string, mark: Mark) => shape(square, mark, looks[mark])

const check = { color: '#a81f17', drawing: '<path d="M12 6.500v11M6.500 12h11"/>' }
const mate = {
  color: '#a81f17',
  drawing:
    '<path stroke-width="2.200" d="M10.300 6 8.700 18M15.300 6l-1.600 12M6.600 9.800h11.500M5.900 14.200h11.500"/>',
}
const won = {
  color: '#d99a10',
  drawing:
    '<path fill="#fff" stroke-width="1.200" stroke-linejoin="round" d="M6.500 16.500h11l1-8-3.700 3L12 7l-2.800 4.500-3.700-3z"/>',
}

/** A badge on the king in check, a line from each piece that attacks it, and a crown for whoever gave mate. */
export function checkShapes(position: Position, orientation: Color): DrawShape[] {
  const found = checkOf(position)
  if (!found) return []
  const { king, from, winner } = found
  const flip = orientation === 'white' ? 1 : -1
  const lines = from.map((square) => {
    const dx = (king.charCodeAt(0) - square.charCodeAt(0)) * 100 * flip
    const dy = (square.charCodeAt(1) - king.charCodeAt(1)) * 100 * flip
    const knight = Math.abs(dx * dy) === 20000 // goes around the corner, like its arrows
    const path = !knight ? `l${dx} ${dy}` : Math.abs(dy) === 200 ? `v${dy}h${dx}` : `h${dx}v${dy}`
    return {
      orig: square as Key,
      below: true,
      customSvg: { html: `<path class="check-line" pathLength="1" d="M50 50${path}"/>` },
    }
  })
  return [
    ...lines,
    shape(king, winner ? 'mate' : 'check', winner ? mate : check),
    // A king that gave mate itself, by stepping aside, may already have the badge of its move.
    ...(winner && winner !== position.move?.to ? [shape(winner, 'won', won)] : []),
  ]
}

/** Worth a look when going through a game. */
export const isNotable = (mark: Mark) => mark !== 'best' && mark !== 'good'
export const isBad = (mark: Mark) => mark === 'inaccuracy' || mark === 'mistake' || mark === 'blunder'
