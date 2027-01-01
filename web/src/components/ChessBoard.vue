<script setup lang="ts">
import { Chessground } from '@lichess-org/chessground'
import type { Api } from '@lichess-org/chessground/api'
import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import { useMutationObserver, useResizeObserver } from '@vueuse/core'
import { computed, onBeforeUnmount, onMounted, shallowRef, useTemplateRef, watch } from 'vue'
import { destinations, type Position } from '@/lib/chess'
import { t } from '@/lib/i18n'
import { planTargets } from '@/lib/plans'
import type { Color } from '@/lib/types'

const props = defineProps<{
  position: Position
  orientation: Color
  /** The side I can move, if any. Before my turn that is a premove. */
  movable?: Color
  /** Arrows that belong to the page, such as the best move. */
  hints?: DrawShape[]
  /** Taps draw instead of moving pieces. */
  drawing?: boolean
  /** Drawings stay when a piece is touched. */
  keep?: boolean
  /** Only a picture. */
  still?: boolean
}>()
/** Arrows and marks that the user drew. */
const shapes = defineModel<DrawShape[]>('shapes', { default: () => [] })
const emit = defineEmits<{ move: [from: string, to: string, premove: boolean] }>()

const element = useTemplateRef('element')
const board = shallowRef<Api>()

const config = computed(() => {
  const { fen, turn, check, move } = props.position
  const mine = props.movable === turn
  return {
    fen,
    orientation: props.orientation,
    turnColor: turn,
    check: check && turn,
    lastMove: move ? [move.from as Key, move.to as Key] : undefined,
    movable: { color: props.movable, dests: mine ? destinations(fen) : new Map<Key, Key[]>() },
  }
})

onMounted(() => {
  board.value = Chessground(element.value!, {
    ...config.value,
    viewOnly: props.still,
    coordinates: !props.still,
    animation: { enabled: !matchMedia('(prefers-reduced-motion: reduce)').matches, duration: 350 },
    movable: {
      ...config.value.movable,
      free: false,
      events: { after: (from, to, { premove }) => emit('move', from, to, premove) },
    },
    premovable: { enabled: true },
    drawable: {
      enabled: !props.still,
      eraseOnMovablePieceClick: !props.keep,
      shapes: shapes.value,
      autoShapes: props.hints ?? [],
      defaultSnapToValidMove: false, // it knows only lines and knight jumps, not the piece
      onChange: (drawn) => (shapes.value = [...drawn]),
    },
  })
})
onBeforeUnmount(() => board.value?.destroy())

/** Arrows of a knight go around the corner, like the piece: first the long way, then the short one. */
function bendKnightArrows() {
  for (const line of element.value?.querySelectorAll('.cg-shapes line') ?? []) {
    const [x1, y1, x2, y2] = ['x1', 'y1', 'x2', 'y2'].map((name) => Number(line.getAttribute(name))) as [number, number, number, number] // prettier-ignore
    // Chessground ends the line a little before the middle of the square, always by less than half a square.
    const gap = Math.hypot(1, 2) - Math.hypot(x2 - x1, y2 - y1)
    const [dx, dy] = [Math.round(x2 - x1), Math.round(y2 - y1)]
    if (Math.abs(dx * dy) !== 2 || gap < 0 || gap > 0.5) continue
    const upFirst = Math.abs(dy) === 2
    const path = document.createElementNS(line.namespaceURI, 'path')
    path.setAttribute(
      'd',
      upFirst
        ? `M${x1},${y1}V${y1 + dy}H${x1 + dx - Math.sign(dx) * gap}`
        : `M${x1},${y1}H${x1 + dx}V${y1 + dy - Math.sign(dy) * gap}`,
    )
    path.setAttribute('fill', 'none')
    path.setAttribute('stroke-linejoin', 'round')
    for (const name of ['stroke', 'stroke-width', 'stroke-linecap', 'marker-end', 'opacity'])
      path.setAttribute(name, line.getAttribute(name)!)
    line.replaceWith(path)
  }
}
// Runs before the browser paints, so the straight line is never visible, not even while drawing.
useMutationObserver(element, bendKnightArrows, { childList: true, subtree: true })
useResizeObserver(element, () => board.value?.redrawAll())

/** Chessground wipes the drawings with every position, so they are always sent along. */
const show = () => board.value?.set({ ...config.value, drawable: { shapes: [...shapes.value] } })

watch(config, (now, before) => {
  if (now.fen !== before.fen && !props.keep && shapes.value.length) shapes.value = []
  show()
  if (now.fen !== before.fen && props.movable === now.turnColor) board.value?.playPremove()
})
watch(
  () => props.hints,
  (hints) => board.value?.setAutoShapes(hints ?? []),
)
watch(shapes, (now) => {
  if (now !== board.value?.state.drawable.shapes) board.value?.setShapes([...now])
})

/** Shows the pieces as they were, after a move that was not made. */
defineExpose({ reset: show })

/** Where an arrow from here may end: on legal moves, and on drawn arrows to remove them. */
function targetsFrom(from: Key) {
  const arrows = shapes.value.flatMap(({ orig, dest }) => (dest ? [{ from: orig, to: dest }] : []))
  const targets = planTargets(props.position.fen, arrows, from)
  for (const arrow of arrows) if (arrow.from === from) targets.add(arrow.to)
  return targets
}

/** Chessground neither shows nor keeps an arrow without a square under the mouse, so it gets none for illegal ones. */
function limitArrow() {
  // Runs after Chessground began to draw and before it first looks where the mouse is.
  requestAnimationFrame(() => {
    const arrow = board.value?.state.drawable.current
    if (!arrow) return
    const targets = targetsFrom(arrow.orig)
    let under: Key | undefined
    Object.defineProperty(arrow, 'mouseSq', {
      get: () => (!arrow.dest || targets.has(arrow.dest) ? under : undefined),
      set: (key?: Key) => {
        under = key
      },
    })
  })
}

// Fingers have no right button, so a layer above the board takes the taps while drawing.
let drawnFrom: Key | undefined
const keyAt = (event: PointerEvent) => board.value?.getKeyAtDomPos([event.clientX, event.clientY])
function startDrawing(event: PointerEvent) {
  drawnFrom = keyAt(event)
}
function endDrawing(event: PointerEvent) {
  const to = keyAt(event)
  if (!drawnFrom || !to || (to !== drawnFrom && !targetsFrom(drawnFrom).has(to))) return
  const shape: DrawShape = { orig: drawnFrom, dest: to === drawnFrom ? undefined : to, brush: 'green' }
  const others = shapes.value.filter((s) => s.orig !== shape.orig || s.dest !== shape.dest)
  shapes.value = others.length < shapes.value.length ? others : [...others, shape]
  drawnFrom = undefined
}
</script>

<template>
  <div
    class="relative aspect-square w-full"
    :role="still ? undefined : 'group'"
    :aria-label="still ? undefined : t('board')"
  >
    <div ref="element" class="size-full" :aria-hidden="still" @mousedown.capture="limitArrow" />
    <div
      v-if="drawing"
      class="absolute inset-0 z-10 cursor-crosshair touch-none"
      @pointerdown="startDrawing"
      @pointerup="endDrawing"
    />
    <slot />
  </div>
</template>
