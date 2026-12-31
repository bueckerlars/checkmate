<script setup lang="ts">
import { Dices, Search, UserPlus } from '@lucide/vue'
import { useLocalStorage } from '@vueuse/core'
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Color } from '@/lib/types'
import ChessPiece from '@/components/ChessPiece.vue'
import ChoiceCell from '@/components/ChoiceCell.vue'
import { friendName, friends, lastSetup, type Setup, useNewGame } from './newGame'

/** The friend to challenge, or the kind of opponent, if the dialog was opened for one. */
const props = defineProps<{ friend?: number; kind?: 'friend' | 'engine' | 'trainer' }>()
const open = defineModel<boolean>('open', { required: true })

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

watch(open, (now) => {
  if (!now) return
  search.value = ''
  const last = String(lastSetup.value?.opponent)
  const friend = [form.value.opponent, last].find(isFriend) ?? String(friends.value[0]?.id ?? '')
  if (props.friend) form.value.opponent = String(props.friend)
  else if (props.kind === 'friend') form.value.opponent = friend
  else if (props.kind) form.value.opponent = props.kind === 'engine' ? ENGINE : TRAINER
  const { opponent } = form.value
  if (!isFriend(opponent) && !(session.engine && [ENGINE, TRAINER].includes(opponent)))
    form.value.opponent = session.engine ? ENGINE : friend
  first.value = form.value.opponent
})

/** Otherwise the first field gets it, and on phones the search would open the keyboard. */
function focusChosen(event: Event) {
  event.preventDefault()
  const dialog = event.target as HTMLElement
  ;(dialog.querySelector<HTMLElement>('input:checked') ?? dialog).focus()
}

const trainer = computed(() => form.value.opponent === TRAINER)
const engine = computed(() => form.value.opponent === ENGINE || trainer.value)
const level = computed(() => t(LEVELS.find(([from]) => form.value.elo >= from)![1]))
const guessed = computed(() => engine.value && form.value.elo < MIN_RATED_ELO)
const canBeRated = computed(() => !trainer.value && !guessed.value)
const ratedText = computed(() => t(trainer.value ? 'trainerUnrated' : guessed.value ? 'strengthGuess' : 'ratedText'))
const submitText = computed(() => {
  if (trainer.value) return t('startTraining')
  return engine.value ? t('startGame') : t('challengeName', friendName(Number(form.value.opponent)))
})

const [busy, start] = useNewGame(() => (open.value = false))
function submit() {
  const { opponent, elo, time, color, rated } = form.value
  const [minutes, increment] =
    time === 'none'
      ? [0, 0]
      : time === 'custom'
        ? [form.value.minutes, form.value.increment]
        : time.split('+').map(Number)
  const setup: Setup = {
    opponent: engine.value ? 0 : Number(opponent),
    elo,
    trainer: trainer.value,
    color,
    initial: minutes! * 60,
    increment: increment!,
    rated: rated && canBeRated.value,
  }
  return start(setup)
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="gap-0 p-0 max-sm:pb-0 sm:max-w-lg sm:p-0" @open-auto-focus="focusChosen">
      <form class="flex max-h-[calc(100dvh-1rem)] min-w-0 flex-col" @submit.prevent="submit">
        <DialogHeader class="px-4 pt-5 pb-3 sm:px-6 sm:pt-6">
          <DialogTitle>{{ t('newGame') }}</DialogTitle>
          <DialogDescription class="sr-only">{{ t('newGameText') }}</DialogDescription>
        </DialogHeader>
        <div class="relative grid min-h-0 gap-4 overflow-y-auto px-4 pt-1 pb-5 sm:px-6">
          <fieldset class="min-w-0">
            <legend class="mb-2 font-medium">{{ t('opponent') }}</legend>
            <div v-if="session.engine" class="grid grid-cols-2 gap-2">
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
              <Search
                class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
              />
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
              <div class="grid gap-2" :class="found.length > 3 && 'sm:grid-cols-2'">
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
              <ChoiceCell v-model="form.color" name="color" value="white" class="justify-center gap-2">
                <ChessPiece piece="king" color="white" class="size-7 rounded-sm bg-board-dark" />{{ t('white') }}
              </ChoiceCell>
              <ChoiceCell v-model="form.color" name="color" value="" class="justify-center gap-2">
                <Dices class="size-5 text-muted-foreground" />{{ t('random') }}
              </ChoiceCell>
              <ChoiceCell v-model="form.color" name="color" value="black" class="justify-center gap-2">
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
        <div class="border-t px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:px-6 sm:pb-4">
          <Button type="submit" size="lg" class="w-full" :disabled="busy || !form.opponent"
            ><span class="truncate">{{ submitText }}</span></Button
          >
        </div>
      </form>
    </DialogContent>
  </Dialog>
</template>
