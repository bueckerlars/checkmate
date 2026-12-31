import { useLocalStorage } from '@vueuse/core'
import type { Move } from 'chess.js'

export const sound = useLocalStorage('sound', true)

let context: AudioContext | undefined
let noise: AudioBuffer | undefined

/** A piece of wood on a board: a short click of noise and a low thud. */
function knock(audio: AudioContext, at: number, pitch: number, volume: number) {
  if (!noise) {
    noise = audio.createBuffer(1, audio.sampleRate * 0.1, audio.sampleRate)
    const samples = noise.getChannelData(0)
    for (let i = 0; i < samples.length; i++) samples[i] = Math.random() * 2 - 1
  }
  const click = new AudioBufferSourceNode(audio, { buffer: noise })
  const wood = new BiquadFilterNode(audio, { type: 'bandpass', frequency: pitch * 7, Q: 1.2 })
  const thud = new OscillatorNode(audio, { frequency: pitch })
  thud.frequency.exponentialRampToValueAtTime(pitch * 0.6, at + 0.08)
  click.connect(wood).connect(fade(audio, at, volume, 0.04))
  thud.connect(fade(audio, at, volume * 0.8, 0.09))
  click.start(at, 0, 0.1)
  thud.start(at)
  thud.stop(at + 0.1)
}

function tone(audio: AudioContext, at: number, frequency: number) {
  const source = new OscillatorNode(audio, { type: 'triangle', frequency })
  source.connect(fade(audio, at, 0.15, 0.22))
  source.start(at)
  source.stop(at + 0.25)
}

function fade(audio: AudioContext, at: number, volume: number, seconds: number) {
  const gain = new GainNode(audio, { gain: 0 })
  gain.gain.setValueAtTime(volume, at)
  gain.gain.exponentialRampToValueAtTime(0.001, at + seconds)
  gain.connect(audio.destination)
  return gain
}

/** Each kind of move sounds different: one knock, two for a capture or castling, and a tone for check. */
export async function playMove(move: Move) {
  if (!sound.value) return
  context ??= new AudioContext()
  const asked = performance.now()
  await context.resume() // browsers wait for the first tap on the page
  if (performance.now() - asked > 500) return // too late to belong to the move
  const at = context.currentTime + 0.01
  if (move.captured) {
    knock(context, at, 260, 0.5)
    knock(context, at + 0.05, 170, 0.7)
  } else {
    knock(context, at, 190, 0.6)
    if (move.isKingsideCastle() || move.isQueensideCastle()) knock(context, at + 0.13, 190, 0.6)
  }
  if (/[+#]$/.test(move.san)) tone(context, at + 0.06, 660)
}
