import { useLocalStorage } from '@vueuse/core'
import type { Move } from 'chess.js'
// Inlined files would be data: URLs, which the Content-Security-Policy does not let us fetch.
import captureUrl from '@/assets/capture.wav?no-inline'
import moveUrl from '@/assets/move.wav?no-inline'

export const sound = useLocalStorage('sound', true)

let context: AudioContext | undefined

// Loaded in advance so that the first move is not late. Only an offline context may decode before the first tap.
const clack = load(moveUrl)
const capture = load(captureUrl)

async function load(url: string) {
  const response = await fetch(url)
  return new OfflineAudioContext(1, 1, 44100).decodeAudioData(await response.arrayBuffer())
}

function play(audio: AudioContext, buffer: AudioBuffer, at: number) {
  const playbackRate = 0.97 + Math.random() * 0.06 // no two real moves sound the same
  const source = new AudioBufferSourceNode(audio, { buffer, playbackRate })
  source.connect(audio.destination)
  source.start(at)
}

/** A piece put down on a wooden board: one clack, two for castling, and a heavier double one for a capture. */
export async function playMove(move: Move) {
  if (!sound.value) return
  context ??= new AudioContext()
  const asked = performance.now()
  await context.resume() // browsers wait for the first tap on the page
  const buffer = await (move.captured ? capture : clack)
  if (performance.now() - asked > 500) return // too late to belong to the move
  play(context, buffer, context.currentTime)
  if (move.isKingsideCastle() || move.isQueensideCastle()) play(context, buffer, context.currentTime + 0.13)
}
