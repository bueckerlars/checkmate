<script setup lang="ts">
import type { DrawShape } from '@lichess-org/chessground/draw'
import type { Key } from '@lichess-org/chessground/types'
import { Download, Eraser, FlipVertical2, Flag, Handshake, PenLine, Undo2, Volume2, VolumeX, X } from '@lucide/vue'
import { useLocalStorage } from '@vueuse/core'
import { computed, onMounted, ref, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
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
  readMove,
  resultText,
  whiteChance,
} from '@/lib/chess'
import { errorText, t } from '@/lib/i18n'
import { playMove, sound } from '@/lib/sound'
import { threatsOf } from '@/lib/threats'
import type { Game, Hint } from '@/lib/types'
import AnalysisPanel from './AnalysisPanel.vue'
import GameChat from './GameChat.vue'
import { markShape } from './marks'
import MoveList from './MoveList.vue'
import PlayerBar from './PlayerBar.vue'
import { shown } from './trainer'
import TrainerPanel from './TrainerPanel.vue'
import { useGame } from './useGame'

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
  set: (to) => (back.value = to === last.value ? undefined : to),
})
const position = computed(() => positions.value[ply.value]!)

// Also when going through a game, but not when it opens.
watch(
  () => game.value && ply.value,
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

// Dragging needs eyes and a steady hand, typing does not.
const typed = ref('')
const typedWrong = ref(false)
watch(typed, () => (typedWrong.value = false))
async function playTyped() {
  const uci = readMove(position.value.fen, typed.value.trim())
  typedWrong.value = !uci
  if (!uci) return
  typed.value = ''
  await play(uci)
}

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

const me = computed(() => game.value?.me || undefined)
const opening = computed(() => (game.value?.moves.length ?? 0) < 2)
const offered = computed(() => game.value?.offer)
const opponent = computed(() => (game.value ? playerName(game.value, opponentOf(game.value)) : ''))
const againstEngine = computed(() => !!game.value && !(game.value.white.id && game.value.black.id))
const canClaim = computed(() => !!game.value?.claim_at && game.value.claim_at * 1000 <= Date.now())

const status = (g: Game) => {
  if (g.result) return `${resultText(g)} ${g.reason ? t(`by_${g.reason}`) : ''}`
  return myTurn(g) ? t('yourTurn') : t('theirTurn', playerName(g, g.moves.length % 2 ? g.black : g.white))
}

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
const say = (text: string) => act('POST', '/messages', { text, ply: ply.value })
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
  <div v-else class="grid grid-cols-[minmax(0,1fr)] gap-x-8 gap-y-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
    <h1 class="sr-only">{{ versus }}</h1>
    <!-- As large as the window allows, so that the board and both clocks are visible together. -->
    <div class="mx-auto w-full max-w-[max(17rem,calc(100dvh-14rem))] lg:max-w-[max(20rem,calc(100dvh-9.5rem))]">
      <PlayerBar
        :game="game"
        :side="other(orientation)"
        :ms="clocks?.[other(orientation)]"
        :active="!game.result && position.turn === other(orientation) && ply === last"
      />
      <div class="my-1.5 flex gap-2">
        <div
          v-if="evaluation"
          class="relative w-3 shrink-0 overflow-hidden rounded-sm bg-neutral-800 ring-1 ring-foreground/20"
          role="img"
          :aria-label="`${t('evaluation')}: ${evaluationText(evaluation, game.reason === 'checkmate' && ply === last)}`"
        >
          <div
            class="absolute inset-x-0 bg-white transition-[height] duration-500 motion-reduce:transition-none"
            :class="orientation === 'white' ? 'bottom-0' : 'top-0'"
            :style="{ height: `${whiteChance(evaluation) * 100}%` }"
          />
        </div>
        <ChessBoard
          ref="board"
          v-model:shapes="shapes"
          :position="position"
          :orientation="orientation"
          :movable="movable"
          :hints="hints"
          :drawing="drawing"
          :keep="keeps"
          class="min-w-0 flex-1"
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
        </ChessBoard>
      </div>
      <PlayerBar
        :game="game"
        :side="orientation"
        :ms="clocks?.[orientation]"
        :active="!game.result && position.turn === orientation && ply === last"
      />
    </div>

    <div class="grid content-start gap-4">
      <div>
        <p class="text-lg font-semibold" role="status">{{ status(game) }}</p>
        <p class="text-sm text-muted-foreground">{{ gameText(game) }}</p>
      </div>

      <div v-if="me && !game.result && offered" class="rounded-lg border bg-card p-3 text-sm">
        <p v-if="offered === me">{{ t('drawOffered') }}</p>
        <template v-else>
          <p class="mb-2 font-medium">{{ t('drawOffer', opponent) }}</p>
          <div class="flex gap-2">
            <Button :disabled="acting" @click="action('POST', '/draw')">{{ t('accept') }}</Button>
            <Button variant="outline" :disabled="acting" @click="action('DELETE', '/draw')">{{ t('decline') }}</Button>
          </div>
        </template>
      </div>
      <div v-if="me && !game.result && canClaim" class="rounded-lg border bg-card p-3 text-sm">
        <p class="mb-2">{{ t('claimText') }}</p>
        <Button :disabled="acting" @click="action('POST', '/claim')">{{ t('claimWin') }}</Button>
      </div>

      <div class="flex flex-wrap gap-2">
        <template v-if="me && !game.result">
          <Button v-if="opening" variant="outline" :disabled="acting" @click="action('POST', '/abort')"
            ><X /> {{ t('abort') }}</Button
          >
          <template v-else>
            <Button variant="outline" @click="resigning = true"><Flag /> {{ t('resign') }}</Button>
            <Button
              v-if="!againstEngine && !offered"
              variant="outline"
              :disabled="acting"
              @click="action('POST', '/draw')"
              ><Handshake /> {{ t('offerDraw') }}</Button
            >
          </template>
        </template>
        <Button v-if="training && me" variant="outline" :disabled="takingBack || !canTakeBack" @click="takeBack"
          ><Undo2 /> {{ t('takeBack') }}</Button
        >
        <Button
          v-if="me && game.result && !opponentOf(game).deleted"
          :disabled="rematching || asked"
          @click="rematch"
          >{{ asked ? t('challengeTo', opponent) : t('rematch') }}</Button
        >
        <Button v-if="game.result" variant="outline" :disabled="exporting" @click="exportPgn"
          ><Download /> {{ t('downloadPgn') }}</Button
        >
        <div class="flex gap-2">
          <Button variant="outline" size="icon" :aria-label="t('flip')" :title="t('flip')" @click="flipped = !flipped"
            ><FlipVertical2
          /></Button>
          <Button
            variant="outline"
            size="icon"
            :aria-label="t('sound')"
            :title="t('sound')"
            :aria-pressed="sound"
            @click="sound = !sound"
            ><Volume2 v-if="sound" /><VolumeX v-else
          /></Button>
          <Button
            :variant="drawing ? 'default' : 'outline'"
            size="icon"
            :aria-label="t('draw')"
            :title="t('draw')"
            :aria-pressed="drawing"
            @click="drawing = !drawing"
            ><PenLine
          /></Button>
          <Button
            v-if="shapes.length"
            variant="outline"
            size="icon"
            :aria-label="t('clearDrawing')"
            :title="t('clearDrawing')"
            @click="shapes = []"
            ><Eraser
          /></Button>
        </div>
      </div>
      <p v-if="drawing" class="text-sm text-muted-foreground">{{ t('drawHint') }}</p>

      <TrainerPanel
        v-if="training && me"
        :side="me"
        :analysis="analysis"
        :positions="positions"
        :ply="ply"
        :threats="threats"
        :tip="ply === last ? tip : undefined"
        :can-ask="canAsk && !asking"
        @ask="ask"
      />
      <MoveList
        v-model:ply="ply"
        :positions="positions"
        :marks="training && !shown.ratings ? undefined : analysis?.marks"
      />
      <form v-if="movable && myTurn(game)" class="grid gap-1.5" @submit.prevent="playTyped">
        <div class="flex gap-2">
          <Input
            v-model="typed"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            :aria-label="t('typeMove')"
            :placeholder="t('typeMove')"
            :aria-invalid="typedWrong || undefined"
          />
          <Button type="submit" variant="outline" :disabled="!typed.trim()">{{ t('playMove') }}</Button>
        </div>
        <p v-if="typedWrong" class="text-sm text-destructive" role="alert">{{ errorText('illegal_move') }}</p>
      </form>
      <AnalysisPanel
        v-if="analysis && game.result && game.result !== '*'"
        v-model:ply="ply"
        v-model:show-best="showBest"
        :game="game"
        :analysis="analysis"
        :positions="positions"
      />
      <GameChat v-if="me && !againstEngine" :game="game" :positions="positions" :send="say" @jump="ply = $event" />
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
