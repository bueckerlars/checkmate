import { useLocalStorage } from '@vueuse/core'
import { watchEffect } from 'vue'

// The names in look.css. An unknown one shows the first.
export const boards = ['blue', 'green', 'brown', 'gray', 'lilac', 'night', 'wood', 'walnut'] as const
/** Pieces are called what their authors call them, except for the ones everybody knows. */
export const pieceSets = { merida: 'Merida', cburnett: '', chessnut: 'Chessnut', mpchess: 'MPChess', celtic: 'Celtic' }

export const board = useLocalStorage<(typeof boards)[number]>('board', 'blue')
export const pieces = useLocalStorage<keyof typeof pieceSets>('pieces', 'merida')

watchEffect(() => Object.assign(document.documentElement.dataset, { board: board.value, pieces: pieces.value }))
