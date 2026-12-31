import type { Mark } from '@/lib/types'

/** How bad moves look, with the signs that chess books use. */
export const marks: Record<Exclude<Mark, ''>, { sign: string; text: string; fill: string }> = {
  inaccuracy: { sign: '?!', text: 'text-inaccuracy', fill: 'fill-inaccuracy' },
  mistake: { sign: '?', text: 'text-mistake', fill: 'fill-mistake' },
  blunder: { sign: '??', text: 'text-blunder', fill: 'fill-blunder' },
}
