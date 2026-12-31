<script setup lang="ts">
import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import {
  Download,
  Ellipsis,
  Eraser,
  Film,
  Flag,
  FlipVertical2,
  Handshake,
  Lightbulb,
  MessageSquare,
  PenLine,
  Undo2,
  Volume2,
  VolumeX,
  X,
} from '@lucide/vue'
import { useEventListener, useLocalStorage } from '@vueuse/core'
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { api, saveFile } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import {
  gameText,
  evaluationText,
  isPromotion,
  myTurn,
  opponentOf,
  other,
  playerName,
  resultText,
  whiteChance,
} from '@/lib/chess'
import { t } from '@/lib/i18n'
import { materialOf } from '@/lib/material'
import { playMove, sound } from '@/lib/sound'
import { threatsOf } from '@/lib/threats'
import type { Color, Game, Hint } from '@/lib/types'
import AnalysisPanel from './AnalysisPanel.vue'
import GameChat from './GameChat.vue'
import GameResult from './GameResult.vue'
import { checkShapes, markShape } from './marks'
import MoveList from './MoveList.vue'
import MoveNav from './MoveNav.vue'
import PlayerBar from './PlayerBar.vue'
import ReviewPanel from './ReviewPanel.vue'
import { shown } from './trainer'
import TrainerPanel from './TrainerPanel.vue'
import TypedMove from './TypedMove.vue'
import { useGame } from './useGame'
import { useReview } from './useReview'

const id = Number(useRoute().params.id)
const router = useRouter()
const { game, missing, failed, load, moves, positions, clocks, analysis, play, act } = useGame(id)
onMounted(load)

const versus = computed(
  () => game.value && t('versus', playerName(game.value, game.value.white), playerName(game.value, game.value.black)),
)
watch(versus, (text) => (document.title = `${text ?? ''} · checkmate`))

// The board shows the newest position until someone looks back.
const back = ref<number>()
const last = computed(() => moves.value.length)
const ply = computed({
  get: () => Math.min(back.value ?? last.value, last.value),
  set: (to) => {
    back.value = to === last.value ? undefined : to
    ended.value = false
  },
})
const review = useReview(id, moves, positions, analysis, ply)
/** What the board shows: the game, or the better line that the review plays instead. */
const track = computed(() => review.line.value?.positions ?? positions.value)
const at = review.at
const position = computed(() => track.value[at.value]!)
const material = computed(() => materialOf(track.value.slice(0, at.value + 1)))
const canReview = computed(() => !!analysis.value && !!game.value?.result && last.value > 0)

/** The game has just ended before my eyes. An old game opens without the big announcement. */
const ended = ref(false)
watch(
  () => game.value?.result,
  (now, before) => {
    if (before === '' && now && now !== '*') ended.value = true
  },
)
useEventListener('keydown', (event) => {
  if (event.key === 'Escape') ended.value = false
})

// Also when going through a game, but not when it opens.
watch(
  () => game.value && at.value,
  (now, before) => {
    if (before !== undefined && now === before + 1) playMove(position.value.move!).catch(console.error)
  },
)

const flipped = ref(false)
const orientation = computed(() => {
  const side = game.value?.me || 'white'
  return flipped.value ? other(side) : side
})
/** Also before my turn, for a premove. */
const movable = computed(
  () => (game.value && !game.value.result && back.value === undefined && game.value.me) || undefined,
)

const board = useTemplateRef('board')
const promoting = ref<{ from: string; to: string }>()
watch(position, () => (promoting.value = undefined))

function move(from: string, to: string, premove: boolean) {
  if (!isPromotion(position.value.fen, from, to)) return play(from + to)
  if (premove) return play(`${from}${to}q`) // there is no time to ask
  promoting.value = { from, to }
}
function promote(piece: string) {
  const { from, to } = promoting.value!
  promoting.value = undefined
  return play(from + to + piece)
}
function cancelPromotion() {
  promoting.value = undefined
  board.value?.reset()
}
const pieces = [
  { piece: 'q', role: 'queen' },
  { piece: 'r', role: 'rook' },
  { piece: 'b', role: 'bishop' },
  { piece: 'n', role: 'knight' },
] as const

// Plans for a game over several days must survive a closed page, in this browser only.
const stored = useLocalStorage<Record<string, DrawShape[]>>('drawings', {})
const passing = ref<DrawShape[]>([])
const keeps = computed(() => !!game.value && !game.value.initial && !game.value.result)
const shapes = computed({
  get: () => (keeps.value ? (stored.value[id] ?? []) : passing.value),
  set: (drawn) => {
    if (!keeps.value) passing.value = drawn
    else if (drawn.length) stored.value = { ...stored.value, [id]: drawn }
    else forget()
  },
})
function forget() {
  stored.value = Object.fromEntries(Object.entries(stored.value).filter(([game]) => game !== String(id)))
}
watch(
  () => game.value?.result,
  (result) => {
    if (result && stored.value[id]) forget()
  },
)
const drawing = ref(false)

const showBest = useLocalStorage('show-best', true)
/** The trainer is watching. */
const training = computed(() => !!game.value?.trainer && !game.value.result)
const evaluation = computed(() => {
  if (training.value && !shown.value.bar) return undefined
  const known = analysis.value?.evaluations
  if (review.line.value) return known?.[review.line.value.from] // the best play keeps what the position is worth
  // While the engine looks at a new move, the bar stays where it was.
  return known?.[ply.value] ?? (training.value ? (known?.at(-1) ?? { cp: 0, mate: 0, best: '' }) : undefined)
})
/** The badge on the piece that moved last. The trainer keeps mine until that piece is gone. */
const badge = computed<DrawShape[]>(() => {
  if (training.value && !shown.value.ratings) return []
  let at = ply.value
  const reply = positions.value[at]?.move
  if (training.value && at === last.value && at > 1 && positions.value[at - 1]!.turn !== game.value!.me) {
    if (reply!.to === positions.value[at - 1]!.move!.to || reply!.isEnPassant()) return []
    at--
  }
  const mark = analysis.value?.marks[at - 1]
  return mark ? [markShape(positions.value[at]!.move!.to, mark)] : []
})
/** What the opponent is up to. */
const threats = computed(() =>
  training.value && shown.value.threats && game.value!.me ? threatsOf(other(game.value!.me), position.value.fen) : [],
)
/** Help with the next move, a little more each time I ask. */
const tip = ref<Hint>()
watch(moves, () => (tip.value = undefined))
const canAsk = computed(
  () =>
    training.value &&
    myTurn(game.value!) &&
    ply.value === last.value &&
    moves.value.length === game.value!.moves.length &&
    (analysis.value?.evaluations.length ?? 0) > last.value, // the engine has looked at the position
)
const [asking, ask] = useBusy(async () => {
  const asked = moves.value
  const level = !tip.value ? 1 : tip.value.from ? 3 : 2
  const answer = await api<Hint>('GET', `/games/${id}/hint?level=${level}`)
  if (asked === moves.value) tip.value = answer
})
const hints = computed<DrawShape[]>(() => {
  if (review.on.value) return [...review.shapes.value, ...(review.line.value ? [] : badge.value)]
  if (training.value && ply.value === last.value) {
    const { from, move } = tip.value ?? { from: '', move: '' }
    return [
      ...threats.value.map((m) => ({ orig: m.from, dest: m.to, brush: 'red' })),
      ...(from
        ? [{ orig: from as Key, dest: (move.slice(2, 4) || undefined) as Key | undefined, brush: 'green' }]
        : []),
      ...badge.value,
    ]
  }
  const best = analysis.value?.evaluations[ply.value]?.best
  if (!best || !(training.value ? shown.value.better : showBest.value)) return badge.value
  return [{ orig: best.slice(0, 2) as Key, dest: best.slice(2, 4) as Key, brush: 'blue' }, ...badge.value]
})

const checks = computed(() => (game.value ? checkShapes(position.value, orientation.value) : []))

const me = computed(() => game.value?.me || undefined)
const bar = (side: Color) => ({
  game: game.value!,
  side,
  ms: clocks.value?.[side],
  active: !game.value!.result && positions.value[last.value]!.turn === side,
  captured: material.value.captured[side],
  lead: side === 'white' ? material.value.lead : -material.value.lead,
})
const opening = computed(() => (game.value?.moves.length ?? 0) < 2)
const offered = computed(() => game.value?.offer)
const opponent = computed(() => (game.value ? playerName(game.value, opponentOf(game.value)) : ''))
const againstEngine = computed(() => !!game.value && !(game.value.white.id && game.value.black.id))
const canClaim = computed(() => !!game.value?.claim_at && game.value.claim_at * 1000 <= Date.now())

const reason = (g: Game) => (g.reason ? t(`by_${g.reason}`) : '')
/** Won and lost have a color, next to the words. */
const tone = computed(() => {
  const { result, me } = game.value!
  if (!result || result === '*') return ''
  if (!me || result === '1/2-1/2') return 'bg-muted'
  return (result === '1-0') === (me === 'white') ? 'bg-success/12' : 'bg-destructive/10'
})

const resigning = ref(false)
const [acting, action] = useBusy((method: string, path: string) => act(method, path))
const [takingBack, takeBack] = useBusy(async () => {
  await act('POST', '/takeback')
  back.value = undefined
})
/** Black cannot take back the first move of White. */
const canTakeBack = computed(() => training.value && !!me.value && last.value > (me.value === 'white' ? 0 : 1))
const [rematching, rematch] = useBusy(async () => {
  const answer = await act('POST', '/rematch')
  if (answer?.game) await router.push(`/games/${answer.game}`)
  else asked.value = true
})
const asked = ref(false)
const [exporting, exportPgn] = useBusy(async () => {
  const { pgn } = await api<{ pgn: string }>('GET', `/games/${id}/pgn`)
  saveFile(pgn, `checkmate-${id}.pgn`)
})
const canRematch = computed(() => !!game.value?.result && !!me.value && !opponentOf(game.value).deleted)

/** What can be done with the whole game. Buttons next to the board, a menu below it. */
const actions = computed(() => {
  if (!game.value) return []
  if (game.value.result) return [{ icon: Download, label: t('downloadPgn'), busy: exporting.value, run: exportPgn }]
  if (!me.value) return []
  const busy = acting.value
  if (opening.value) return [{ icon: X, label: t('abort'), busy, run: () => action('POST', '/abort') }]
  const resign = { icon: Flag, label: t('resign'), busy, run: () => (resigning.value = true) }
  if (againstEngine.value || offered.value) return [resign]
  return [{ icon: Handshake, label: t('offerDraw'), busy, run: () => action('POST', '/draw') }, resign]
})

const say = (text: string) => act('POST', '/messages', { text, ply: ply.value })
const chatting = computed(() => !!me.value && !againstEngine.value)
/** Next to the board there is only room for the moves or the chat. Below it, both are there. */
const tab = ref<'moves' | 'chat'>('moves')
const chat = useTemplateRef('chat')
/** How many messages I have seen, for each game. */
const seen = useLocalStorage<Record<string, number>>('chat-seen', {})
const unread = computed(() => {
  const g = game.value
  if (!g?.me) return 0
  return g.messages.slice(seen.value[id] ?? 0).filter((m) => m.user !== g[g.me as 'white' | 'black'].id).length
})
const chatLabel = computed(() => (unread.value ? `${t('chat')}, ${t('unread', unread.value)}` : t('chat')))
</script>

<template>
  <EmptyState v-if="missing" :title="t('gameMissing')" :text="t('gameMissingText')">
    <Button as-child
      ><RouterLink to="/">{{ t('play') }}</RouterLink></Button
    >
  </EmptyState>
  <template v-else-if="!game">
    <PageHeader :title="t('board')" class="sr-only" />
    <PageSkeleton :failed="failed" @retry="load" />
  </template>
  <div
    v-else
    class="grid grid-cols-[minmax(0,1fr)] justify-center gap-x-6 gap-y-2 max-md:-mt-3 lg:grid-cols-[minmax(0,max(20rem,calc(100dvh-10.5rem)))_var(--panel)] lg:[--panel:20rem] xl:[--panel:22rem] min-[90rem]:[--panel:24rem]"
  >
    <h1 class="sr-only">{{ versus }}</h1>
    <!-- As large as the window allows, so that the board and both clocks are visible together. -->
    <div class="max-md:-mx-4">
      <div class="mx-auto w-full max-w-[max(17rem,calc(100dvh-14rem))] lg:max-w-none">
        <PlayerBar v-bind="bar(other(orientation))" class="max-md:px-3" />
        <div class="relative my-2">
          <!-- In the space around the board, so that the board keeps its size: above it on phones, else beside it. -->
          <div
            v-if="evaluation"
            class="absolute inset-x-0 -top-1.5 h-1.5 overflow-hidden bg-neutral-800 ring-1 ring-foreground/20 md:inset-y-0 md:right-auto md:-left-5 md:h-full md:w-3 md:rounded-sm"
            role="img"
            :aria-label="`${t('evaluation')}: ${evaluationText(evaluation, !review.line.value && game.reason === 'checkmate' && ply === last)}`"
          >
            <div
              class="absolute h-full w-(--white) bg-white transition-[width,height] duration-250 motion-reduce:transition-none md:h-(--white) md:w-full"
              :class="orientation === 'white' ? 'bottom-0 left-0' : 'top-0 right-0'"
              :style="{ '--white': `${whiteChance(evaluation) * 100}%` }"
            />
          </div>
          <ChessBoard
            ref="board"
            v-model:shapes="shapes"
            :position="position"
            :orientation="orientation"
            :movable="movable"
            :hints="[...checks, ...hints]"
            :drawing="drawing"
            :keep="keeps"
            class="md:[&_cg-board]:rounded-md"
            @move="move"
          >
            <div
              v-if="promoting"
              class="absolute inset-0 z-20 flex items-center justify-center bg-black/40"
              role="dialog"
              :aria-label="t('promote')"
              @click.self="cancelPromotion"
              @keydown.esc="cancelPromotion"
            >
              <div class="flex rounded-lg bg-popover p-1.5 shadow-lg">
                <button
                  v-for="(p, i) in pieces"
                  :key="p.piece"
                  :ref="(e) => !i && (e as HTMLElement | null)?.focus()"
                  type="button"
                  class="cg-wrap relative size-14 rounded-md outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring sm:size-16"
                  :aria-label="t(p.role)"
                  @click="promote(p.piece)"
                >
                  <component :is="'piece'" :class="[p.role, game.me]" class="promotion-piece" />
                </button>
              </div>
            </div>
            <div
              v-if="ended && ply === last"
              class="absolute inset-0 z-20 flex animate-in items-center justify-center bg-black/30 p-4 delay-1200 duration-200 fill-mode-backwards fade-in motion-reduce:animate-none md:rounded-md"
              @click.self="ended = false"
            >
              <section :aria-label="t('result')" class="w-full max-w-80 rounded-lg bg-popover p-5 shadow-lg">
                <p class="text-2xl font-semibold tracking-tight wrap-anywhere">{{ resultText(game) }}</p>
                <p class="mb-4 text-muted-foreground">{{ reason(game) }}</p>
                <GameResult :game="game" :analysis="analysis" />
                <div class="mt-5 grid gap-2">
                  <Button v-if="canRematch" size="lg" :disabled="rematching || asked" @click="rematch">{{
                    asked ? t('challengeTo', opponent) : t('rematch')
                  }}</Button>
                  <Button v-if="canReview" variant="secondary" size="lg" class="font-medium" @click="review.start"
                    ><Film /> {{ t('gameReview') }}</Button
                  >
                  <!-- There is nothing to review without Stockfish or without a move. -->
                  <Button v-else variant="secondary" size="lg" class="font-medium" @click="ended = false">{{
                    t('lookAtGame')
                  }}</Button>
                </div>
              </section>
            </div>
          </ChessBoard>
        </div>
        <PlayerBar v-bind="bar(orientation)" class="max-md:px-3" />
      </div>
    </div>

    <div class="relative min-w-0 lg:min-h-[min(42rem,calc(100dvh-4rem))]">
      <!-- One surface as high as the board and both players. Below the board, the controls come first. -->
      <div
        class="mx-auto flex max-w-[max(24rem,calc(100dvh-14rem))] flex-col gap-2 lg:absolute lg:inset-0 lg:max-w-none lg:gap-0 lg:overflow-hidden lg:rounded-lg lg:border lg:bg-card"
      >
        <ReviewPanel
          v-if="review.on.value"
          class="shrink-0 max-lg:order-first lg:border-b lg:p-3"
          :review="review"
          :positions="track"
          :analysis="analysis"
          :last="last"
          :played="positions[ply]!.move?.san ?? ''"
        />
        <div class="shrink-0 lg:border-b lg:p-3" :class="tone && [tone, 'max-lg:rounded-lg max-lg:p-3']">
          <div class="flex items-start gap-2">
            <div class="min-w-0 flex-1">
              <p role="status" class="leading-6 font-semibold wrap-anywhere" :class="game.result && 'text-lg'">
                <template v-if="game.result"
                  >{{ resultText(game) }}{{ ' '
                  }}<span class="block text-sm font-normal">{{ reason(game) }}</span></template
                >
                <span
                  v-else-if="myTurn(game)"
                  class="inline-block rounded-md bg-primary px-2 text-sm leading-6 text-primary-foreground"
                  >{{ t('yourTurn') }}</span
                >
                <template v-else>{{
                  t('theirTurn', playerName(game, game.moves.length % 2 ? game.black : game.white))
                }}</template>
              </p>
              <p class="text-sm text-muted-foreground">{{ gameText(game) }}</p>
            </div>
            <div class="-mt-0.5 -mr-1.5 flex text-muted-foreground">
              <Button
                v-if="shapes.length"
                variant="ghost"
                size="icon"
                :aria-label="t('clearDrawing')"
                :title="t('clearDrawing')"
                @click="shapes = []"
                ><Eraser
              /></Button>
              <Button
                variant="ghost"
                size="icon"
                class="aria-pressed:bg-info aria-pressed:text-info-foreground"
                :aria-label="t('draw')"
                :title="t('draw')"
                :aria-pressed="drawing"
                @click="drawing = !drawing"
                ><PenLine
              /></Button>
              <Button
                variant="ghost"
                size="icon"
                :aria-label="t('sound')"
                :title="t('sound')"
                :aria-pressed="sound"
                @click="sound = !sound"
                ><Volume2 v-if="sound" /><VolumeX v-else
              /></Button>
              <Button variant="ghost" size="icon" :aria-label="t('flip')" :title="t('flip')" @click="flipped = !flipped"
                ><FlipVertical2
              /></Button>
            </div>
          </div>
          <GameResult
            v-if="game.result && game.result !== '*' && !review.on.value"
            :game="game"
            :analysis="analysis"
            class="mt-2"
          />
          <!-- The announcement on the board has the same buttons. -->
          <div v-if="!review.on.value && (canRematch || canReview)" class="mt-3 flex flex-wrap gap-2">
            <Button
              v-if="canRematch"
              :variant="ended ? 'secondary' : 'default'"
              class="flex-1"
              :disabled="rematching || asked"
              @click="rematch"
              >{{ asked ? t('challengeTo', opponent) : t('rematch') }}</Button
            >
            <Button v-if="canReview" variant="secondary" class="flex-1" @click="review.start"
              ><Film /> {{ t('gameReview') }}</Button
            >
          </div>
          <p v-if="drawing" class="mt-2 text-sm text-muted-foreground">{{ t('drawHint') }}</p>
          <div v-if="me && !game.result && offered" class="mt-3 text-sm">
            <p v-if="offered === me">{{ t('drawOffered') }}</p>
            <template v-else>
              <p class="mb-2 font-medium">{{ t('drawOffer', opponent) }}</p>
              <div class="flex gap-2">
                <Button class="flex-1" :disabled="acting" @click="action('POST', '/draw')">{{ t('accept') }}</Button>
                <Button class="flex-1" variant="secondary" :disabled="acting" @click="action('DELETE', '/draw')">{{
                  t('decline')
                }}</Button>
              </div>
            </template>
          </div>
          <div v-if="me && !game.result && canClaim" class="mt-3 text-sm">
            <p class="mb-2">{{ t('claimText') }}</p>
            <Button class="w-full" :disabled="acting" @click="action('POST', '/claim')">{{ t('claimWin') }}</Button>
          </div>
        </div>

        <div v-if="chatting" class="flex shrink-0 gap-1 border-b p-1.5 max-lg:hidden">
          <Button
            v-for="(label, name) in { moves: t(game.result ? 'analysis' : 'moves'), chat: t('chat') }"
            :key="name"
            variant="ghost"
            class="flex-1 text-muted-foreground aria-pressed:bg-secondary aria-pressed:text-foreground"
            :aria-pressed="tab === name"
            :aria-label="name === 'chat' ? chatLabel : undefined"
            @click="tab = name"
            >{{ label
            }}<span
              v-if="name === 'chat' && unread"
              class="min-w-5 rounded-full bg-primary px-1.5 text-center text-xs leading-5 text-primary-foreground tabular-nums"
              >{{ unread }}</span
            ></Button
          >
        </div>

        <div
          class="flex min-h-0 flex-1 flex-col gap-2 lg:gap-0 lg:overflow-y-auto"
          :class="chatting && tab === 'chat' && 'lg:hidden'"
        >
          <TrainerPanel
            v-if="training && me"
            class="shrink-0 lg:border-b lg:p-3"
            :side="me"
            :analysis="analysis"
            :positions="positions"
            :ply="ply"
            :threats="threats"
            :tip="ply === last ? tip : undefined"
          />
          <MoveList
            v-model:ply="review.chosen.value"
            class="max-lg:border-y max-md:-mx-4 max-md:px-2 lg:min-h-32 lg:flex-[1_1_0]"
            :positions="positions"
            :marks="training && !shown.ratings ? undefined : analysis?.marks"
          />
          <AnalysisPanel
            v-if="analysis && game.result && game.result !== '*' && !review.on.value"
            v-model:ply="ply"
            v-model:show-best="showBest"
            class="shrink-0 max-lg:pt-1 lg:border-t lg:p-3"
            :game="game"
            :analysis="analysis"
            :positions="positions"
          />
          <TypedMove
            v-if="me && !game.result"
            class="shrink-0 lg:border-t lg:p-1.5"
            :fen="position.fen"
            :ready="!!movable && myTurn(game)"
            @play="play"
          />
        </div>
        <GameChat
          v-if="chatting"
          ref="chat"
          class="min-h-0 flex-1"
          :class="tab === 'moves' && 'lg:hidden'"
          :game="game"
          :positions="positions"
          :send="say"
          @jump="review.chosen.value = $event"
          @seen="seen = { ...seen, [id]: game.messages.length }"
        />

        <div class="shrink-0 max-lg:order-first lg:border-t lg:p-2">
          <div class="flex gap-1.5">
            <MoveNav
              v-model:ply="review.step.value"
              :last="track.length - 1"
              :first="review.line.value?.from"
              :short="training"
            />
            <!-- As wide with every text, so that nothing moves under the finger. -->
            <Button
              v-if="training && me"
              variant="secondary"
              class="flex-[2_1_6rem] px-0"
              :disabled="!canAsk || asking || !!tip?.move"
              @click="ask"
              ><Lightbulb /> {{ t(!tip ? 'tip' : tip.from ? 'showMove' : 'showPiece') }}</Button
            >
            <Button
              v-if="training && me"
              variant="secondary"
              class="flex-1 px-0"
              :aria-label="t('takeBack')"
              :title="t('takeBack')"
              :disabled="takingBack || !canTakeBack"
              @click="takeBack"
              ><Undo2
            /></Button>
            <Button
              v-if="chatting"
              variant="secondary"
              class="relative flex-1 px-0 lg:hidden"
              :aria-label="chatLabel"
              @click="(chat!.$el as HTMLElement).scrollIntoView({ block: 'center' })"
              ><MessageSquare /><span
                v-if="unread"
                class="absolute -top-1 -right-1 min-w-5 rounded-full bg-primary px-1 text-center text-xs leading-5 text-primary-foreground tabular-nums"
                >{{ unread }}</span
              ></Button
            >
            <DropdownMenu v-if="actions.length">
              <DropdownMenuTrigger as-child>
                <Button variant="secondary" class="flex-1 px-0 lg:hidden" :aria-label="t('more')"><Ellipsis /></Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-56">
                <DropdownMenuItem v-for="a in actions" :key="a.label" :disabled="a.busy" @select="a.run()"
                  ><component :is="a.icon" /> {{ a.label }}</DropdownMenuItem
                >
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
          <div v-if="actions.length" class="mt-1 flex justify-center gap-1 max-lg:hidden">
            <Button
              v-for="a in actions"
              :key="a.label"
              variant="ghost"
              class="text-muted-foreground"
              :disabled="a.busy"
              @click="a.run()"
              ><component :is="a.icon" /> {{ a.label }}</Button
            >
          </div>
        </div>
      </div>
    </div>
    <ConfirmDialog
      v-model:open="resigning"
      :title="t('resign')"
      :text="t('resignText')"
      :action="t('resign')"
      @confirm="action('POST', '/resign')"
    />
  </div>
</template>

<style scoped>
.promotion-piece {
  position: absolute;
  inset: 4px;
  width: auto;
  height: auto;
  pointer-events: none;
}
</style>
