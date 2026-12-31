import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import type { Mark } from '@/lib/types'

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
export const markShape = (square: string, mark: Mark): DrawShape => ({
  orig: square as Key,
  customSvg: { html: `<g transform="translate(60 2) scale(1.6)" data-mark="${mark}">${badge(looks[mark])}</g>` },
})

/** Worth a look when going through a game. */
export const isNotable = (mark: Mark) => mark !== 'best' && mark !== 'good'
export const isBad = (mark: Mark) => mark === 'inaccuracy' || mark === 'mistake' || mark === 'blunder'
