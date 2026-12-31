<script setup lang="ts">
import { Dices, Search, UserPlus } from '@lucide/vue'
import { useLocalStorage } from '@vueuse/core'
import { validateFen } from 'chess.js'
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { gameText, other, replay } from '@/lib/chess'
import { t } from '@/lib/i18n'
import { loadLobby, lobby } from '@/lib/live'
import { session } from '@/lib/session'
import type { Challenge, Color, Game } from '@/lib/types'
import ChessPiece from '@/components/ChessPiece.vue'
import ChoiceCell from '@/components/ChoiceCell.vue'
import GameLayout from './GameLayout.vue'
import { friendName, friends, lastSetup, type Setup, startGame } from './newGame'
import PlayerBar from './PlayerBar.vue'

const ENGINE = '0'
const TRAINER = 'trainer'
/** As on the server, see internal/domain/challenge.go. */
const MIN_RATED_ELO = 1320
const TIMES = [
  { value: '1+0', kind: 'bullet' },
  { value: '3+2', kind: 'blitz' },
  { value: '5+0', kind: 'blitz' },
  { value: '10+0', kind: 'rapid' },
  { value: '15+10', kind: 'rapid' },
  { value: '30+0', kind: 'rapid' },
] as const
const LEVELS = [
  [2500, 'level_grandmaster'],
  [2300, 'level_master'],
  [2000, 'level_expert'],
  [1600, 'level_club'],
  [1200, 'level_intermediate'],
  [800, 'level_casual'],
  [0, 'level_beginner'],
] as const

// The next game is often like the last one.
const form = useLocalStorage(
  'new-game',
  {
    opponent: '',
    elo: 1400,
    time: '10+0',
    minutes: 20,
    increment: 5,
    color: '' as Color | '',
    rated: true,
  },
  { mergeDefaults: true },
)

const isFriend = (id: string) => friends.value.some((f) => String(f.id) === id)
const search = ref('')
/** Stays at the top of the list, so that nobody has to look for the one that is chosen already. */
const first = ref('')
const found = computed(() => {
  const text = search.value.trim().toLowerCase()
  return friends.value
    .filter((f) => f.username.toLowerCase().includes(text))
    .sort((a, b) => Number(String(b.id) === first.value) - Number(String(a.id) === first.value))
})

const router = useRouter()
/** What was chosen on the page before: the kind of opponent, or the id of a friend. */
const route = useRoute()
const wanted = String(route.params.opponent ?? '')
/** Only friends are left to choose from, or nobody. */
const kind = computed(() => (/^\d/.test(wanted) ? 'friend' : wanted && session.engine ? wanted : ''))

const ready = ref(false)
watch(
  lobby,
  (now) => {
    if (!now || ready.value) return
    const last = String(lastSetup.value?.opponent)
    const friend = [wanted, form.value.opponent, last].find(isFriend) ?? String(friends.value[0]?.id ?? '')
    if (kind.value === 'friend') form.value.opponent = friend
    else if (kind.value) form.value.opponent = kind.value === 'engine' ? ENGINE : TRAINER
    const { opponent } = form.value
    if (!isFriend(opponent) && !(session.engine && kind.value !== 'friend' && [ENGINE, TRAINER].includes(opponent)))
      form.value.opponent = session.engine && kind.value !== 'friend' ? ENGINE : friend
    if (!form.value.opponent) return router.replace('/friends')
    first.value = form.value.opponent
    ready.value = true
  },
  { immediate: true },
)

const trainer = computed(() => form.value.opponent === TRAINER)
const engine = computed(() => form.value.opponent === ENGINE || trainer.value)
const level = computed(() => t(LEVELS.find(([from]) => form.value.elo >= from)![1]))
const guessed = computed(() => engine.value && form.value.elo < MIN_RATED_ELO)
/** Go on from this position, which comes from an imported game. */
const from = computed(() => {
  const fen = String(route.query.start ?? '')
  return engine.value && validateFen(fen).ok ? fen : ''
})
const canBeRated = computed(() => !trainer.value && !guessed.value && !from.value)
const ratedText = computed(() =>
  t(trainer.value ? 'trainerUnrated' : from.value ? 'positionUnrated' : guessed.value ? 'strengthGuess' : 'ratedText'),
)
const submitText = computed(() => {
  if (trainer.value) return t('startTraining')
  return engine.value ? t('startGame') : t('challengeName', friendName(Number(form.value.opponent)))
})

const title = computed(() =>
  t(
    kind.value === 'engine'
      ? 'playEngine'
      : kind.value === 'trainer'
        ? 'playCoach'
        : kind.value
          ? 'playFriend'
          : 'newGame',
  ),
)

const setup = computed<Setup>(() => {
  const { opponent, elo, time, color, rated } = form.value
  const [minutes, increment] =
    time === 'none'
      ? [0, 0]
      : time === 'custom'
        ? [form.value.minutes, form.value.increment]
        : time.split('+').map(Number)
  return {
    opponent: engine.value ? 0 : Number(opponent),
    elo,
    trainer: trainer.value,
    start: from.value,
    color,
    initial: minutes! * 60,
    increment: increment!,
    rated: rated && canBeRated.value,
  }
})

/** The game as it will be, for the board. */
const preview = computed<Game>(() => {
  const { opponent, elo, color, ...settings } = setup.value
  const player = (id: number, name = '', rating = 0) => ({ id, name, rating, deleted: false, change: 0, ms: 0 })
  const me = color || 'white'
  const mine = player(session.user!.id, session.user!.username, session.user!.rating)
  const friend = friends.value.find((f) => f.id === opponent)
  const theirs = player(opponent, friend?.username, friend?.rating)
  return {
    ...settings,
    id: 0,
    me,
    white: me === 'white' ? mine : theirs,
    black: me === 'white' ? theirs : mine,
    engine_elo: elo,
    start: from.value,
    moves: [],
    offer: '',
    result: '',
    reason: '',
    turn_at: 0,
    claim_at: 0,
    ended_at: 0,
    messages: [],
  }
})
const side = computed(() => preview.value.me as Color)
const bar = (of: Color) => ({
  game: preview.value,
  side: of,
  ms: setup.value.initial ? setup.value.initial * 1000 : undefined,
  active: false,
  captured: [],
  lead: 0,
  undecided: !form.value.color,
})
const start = computed(() => replay([], from.value)[0]!)

/** My challenge that nobody has answered yet. */
const sent = ref<Challenge>()
const refused = ref(false)
let before: number[] = []
const [busy, submit] = useBusy(async () => {
  refused.value = false
  before = lobby.value!.games.map((g) => g.id)
  const game = await startGame(setup.value)
  // Going back should not lead to the settings of a game that has started.
  if (game) return router.replace(`/games/${game}`)
  await loadLobby()
  const mine = lobby.value!.challenges.filter((c) => c.to === setup.value.opponent)
  sent.value = mine.sort((a, b) => b.id - a.id)[0]
  if (!sent.value) await follow()
})
/** The challenge is gone: the game has started, or nobody wants it. */
async function follow() {
  const game = lobby.value!.games.find(
    (g) => !before.includes(g.id) && [g.white.id, g.black.id].includes(setup.value.opponent),
  )
  sent.value = undefined
  if (game) await router.replace(`/games/${game.id}`)
  else refused.value = true
}
watch(lobby, (now) => {
  if (now && sent.value && !withdrawing.value && !now.challenges.some((c) => c.id === sent.value!.id)) return follow()
})
const [withdrawing, withdraw] = useBusy(async () => {
  await api('DELETE', `/challenges/${sent.value!.id}`)
  sent.value = undefined
})
</script>

<template>
  <template v-if="!ready">
    <PageHeader :title="title" class="sr-only" />
    <PageSkeleton />
  </template>
  <GameLayout v-else small>
    <template #board>
      <PlayerBar v-bind="bar(other(side))" />
      <ChessBoard
        :position="start"
        :orientation="side"
        class="my-2 [&_cg-board]:rounded-md max-md:[&_coords]:hidden!"
      />
      <PlayerBar v-bind="bar(side)" />
    </template>

    <div v-if="sent" class="flex flex-1 flex-col gap-4 py-2 lg:p-5">
      <h1 class="text-xl font-semibold tracking-tight wrap-anywhere" role="status">
        {{ t('challengeTo', sent.to_name) }}
      </h1>
      <p>{{ gameText(preview) }}, {{ sent.color ? t('youPlay', t(sent.color)) : t('randomColor') }}</p>
      <p class="text-muted-foreground">{{ t('waitHere', sent.to_name) }}</p>
      <Button variant="secondary" size="lg" class="lg:mt-auto" :disabled="withdrawing" @click="withdraw">{{
        t('withdraw')
      }}</Button>
    </div>
    <form v-else class="flex min-h-0 min-w-0 flex-1 flex-col" @submit.prevent="submit">
      <h1 class="pt-1 pb-3 text-xl font-semibold tracking-tight lg:px-5 lg:pt-5">{{ title }}</h1>
      <div class="relative grid min-h-0 flex-1 content-start gap-5 pb-5 lg:overflow-y-auto lg:px-5 lg:pt-1">
        <p v-if="from" class="text-muted-foreground">{{ t('fromPosition') }} {{ t('theirTurn', t(start.turn)) }}.</p>
        <p v-if="refused" role="alert" class="rounded-md bg-muted p-3 text-sm">{{ t('notAccepted') }}</p>
        <fieldset v-if="!kind || kind === 'friend'" class="min-w-0">
          <legend class="mb-2 font-medium">{{ t('opponent') }}</legend>
          <div v-if="session.engine && !kind" class="grid grid-cols-2 gap-2">
            <ChoiceCell v-model="form.opponent" name="opponent" :value="ENGINE" class="gap-2.5 p-2">
              <PlayerAvatar :id="0" name="Stockfish" />
              <span class="min-w-0"
                ><span class="block font-medium">{{ t('engine') }}</span
                ><span class="block text-xs text-muted-foreground">{{ t('engineText') }}</span></span
              >
            </ChoiceCell>
            <ChoiceCell v-model="form.opponent" name="opponent" :value="TRAINER" class="gap-2.5 p-2">
              <ChessPiece piece="knight" color="white" class="size-9 rounded-md bg-board-dark" />
              <span class="min-w-0"
                ><span class="block font-medium">{{ t('coach') }}</span
                ><span class="block text-xs text-muted-foreground">{{ t('coachText') }}</span></span
              >
            </ChoiceCell>
          </div>
          <div v-if="friends.length > 6" class="relative mt-2">
            <Search class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
            <!-- Enter would start the game. -->
            <Input
              v-model="search"
              type="search"
              class="pl-9"
              autocomplete="off"
              :aria-label="t('searchFriends')"
              :placeholder="t('searchFriends')"
              @keydown.enter.prevent
            />
          </div>
          <!-- The half row at the end shows that there is more. -->
          <div
            v-if="found.length"
            class="relative -mx-1 mt-1 overflow-y-auto p-1"
            :class="found.length > 3 && 'max-h-36'"
          >
            <div class="grid gap-2" :class="found.length > 3 && 'sm:max-lg:grid-cols-2'">
              <ChoiceCell
                v-for="f in found"
                :key="f.id"
                v-model="form.opponent"
                name="opponent"
                :value="String(f.id)"
                class="gap-2.5 px-2"
              >
                <PlayerAvatar :id="f.id" :name="f.username" class="size-8" />
                <span class="min-w-0 flex-1 truncate font-medium" :title="f.username">{{ f.username }}</span>
                <span class="text-muted-foreground tabular-nums">{{ f.rating }}</span>
              </ChoiceCell>
            </div>
          </div>
          <p v-else-if="search" class="mt-3 text-muted-foreground" role="status">{{ t('nobodyFound') }}</p>
          <Button v-else as-child variant="ghost" class="mt-2 -ml-2 text-muted-foreground">
            <RouterLink to="/friends"><UserPlus /> {{ t('inviteFriend') }}</RouterLink>
          </Button>
        </fieldset>

        <div v-if="engine">
          <div class="flex items-baseline justify-between gap-3">
            <Label for="elo">{{ t('strength') }}</Label>
            <output for="elo"
              >{{ level }} <span class="ml-1.5 font-semibold tabular-nums">{{ form.elo }} Elo</span></output
            >
          </div>
          <input
            id="elo"
            v-model.number="form.elo"
            type="range"
            min="400"
            max="3190"
            step="10"
            :aria-valuetext="`${form.elo} Elo, ${level}`"
            class="mt-1 -mb-2 block h-8 w-full cursor-pointer accent-info pointer-coarse:h-11"
          />
        </div>

        <fieldset class="min-w-0">
          <legend class="mb-2 font-medium">{{ t('time') }}</legend>
          <div class="grid grid-cols-4 gap-2">
            <ChoiceCell
              v-for="o in TIMES"
              :key="o.value"
              v-model="form.time"
              name="time"
              :value="o.value"
              class="flex-col justify-center"
            >
              <span class="font-semibold tabular-nums">{{ o.value }}</span>
              <span class="text-xs text-muted-foreground">{{ t(o.kind) }}</span>
            </ChoiceCell>
            <ChoiceCell v-model="form.time" name="time" value="none" class="justify-center px-2 text-center">
              {{ t('noLimit') }}
            </ChoiceCell>
            <ChoiceCell v-model="form.time" name="time" value="custom" class="justify-center px-2 text-center">
              {{ t('custom') }}
            </ChoiceCell>
          </div>
          <p v-if="form.time === 'none'" class="mt-2 text-xs text-muted-foreground">{{ t('noLimitText') }}</p>
          <div v-if="form.time === 'custom'" class="mt-3 grid grid-cols-2 items-end gap-3">
            <div class="grid gap-2">
              <Label for="minutes">{{ t('minutes') }}</Label>
              <Input id="minutes" v-model.number="form.minutes" type="number" min="1" max="180" required />
            </div>
            <div class="grid gap-2">
              <Label for="increment">{{ t('increment') }}</Label>
              <Input id="increment" v-model.number="form.increment" type="number" min="0" max="180" required />
            </div>
          </div>
        </fieldset>

        <fieldset class="min-w-0">
          <legend class="mb-2 font-medium">{{ t('color') }}</legend>
          <div class="grid grid-cols-3 gap-2">
            <ChoiceCell v-model="form.color" name="color" value="white" class="flex-col justify-center gap-1 py-2">
              <ChessPiece piece="king" color="white" class="size-7 rounded-sm bg-board-dark" />{{ t('white') }}
            </ChoiceCell>
            <ChoiceCell v-model="form.color" name="color" value="" class="flex-col justify-center gap-1 py-2">
              <Dices class="size-7 p-0.5 text-muted-foreground" />{{ t('random') }}
            </ChoiceCell>
            <ChoiceCell v-model="form.color" name="color" value="black" class="flex-col justify-center gap-1 py-2">
              <ChessPiece piece="king" color="black" class="size-7 rounded-sm bg-board-light" />{{ t('black') }}
            </ChoiceCell>
          </div>
        </fieldset>

        <div class="flex items-center justify-between gap-4">
          <div>
            <Label for="rated">{{ t('rated') }}</Label>
            <p class="mt-1 text-xs text-muted-foreground">{{ ratedText }}</p>
          </div>
          <Switch
            id="rated"
            :model-value="form.rated && canBeRated"
            :disabled="!canBeRated"
            @update:model-value="form.rated = $event"
          />
        </div>
      </div>
      <!-- Always in reach, also on phones, where the settings go on below the bottom bar. -->
      <div
        class="sticky bottom-[calc(3.75rem+env(safe-area-inset-bottom))] z-10 -mx-4 border-t bg-background px-4 py-3 md:bottom-0 lg:static lg:mx-0 lg:bg-transparent lg:px-5 lg:py-4"
      >
        <Button type="submit" size="lg" class="w-full" :disabled="busy"
          ><span class="truncate">{{ submitText }}</span></Button
        >
      </div>
    </form>
  </GameLayout>
</template>
