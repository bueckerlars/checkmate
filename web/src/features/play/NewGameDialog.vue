<script setup lang="ts">
import { useLocalStorage } from '@vueuse/core'
import { computed, watch } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { lobby } from '@/lib/live'
import { session } from '@/lib/session'
import type { Color } from '@/lib/types'
import ChoiceGroup from './ChoiceGroup.vue'

/** The friend to challenge, if the dialog was opened for one. */
const props = defineProps<{ friend?: number }>()
const open = defineModel<boolean>('open', { required: true })
const router = useRouter()

const ENGINE = '0'
/** As on the server, see internal/domain/challenge.go. */
const MIN_RATED_ELO = 1320
const PRESETS = ['1+0', '3+2', '5+0', '10+0', '15+10', '30+0']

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
    mode: 'normal',
  },
  { mergeDefaults: true },
)

const friends = computed(() => lobby.value?.friends.filter((f) => f.state === 'friend') ?? [])
const opponents = computed(() => [
  ...(session.engine ? [{ value: ENGINE, label: 'Stockfish' }] : []),
  ...friends.value.map((f) => ({ value: String(f.id), label: `${f.username} (${f.rating})` })),
])
watch(open, (now) => {
  if (!now) return
  if (props.friend) form.value.opponent = String(props.friend)
  if (!opponents.value.some((o) => o.value === form.value.opponent))
    form.value.opponent = opponents.value[0]?.value ?? ''
})

const engine = computed(() => form.value.opponent === ENGINE)
const trainer = computed(() => engine.value && form.value.mode === 'trainer')
const canBeRated = computed(() => !engine.value || (!trainer.value && form.value.elo >= MIN_RATED_ELO))
const modes = computed(() => [
  { value: 'normal', label: t('normal') },
  { value: 'trainer', label: t('trainer') },
])
const times = computed(() => [
  ...PRESETS.map((p) => ({ value: p, label: p })),
  { value: 'custom', label: t('custom') },
  { value: 'none', label: t('noLimit') },
])
const colors = computed(() => [
  { value: '' as const, label: t('random') },
  { value: 'white' as const, label: t('white') },
  { value: 'black' as const, label: t('black') },
])

const [busy, submit] = useBusy(async () => {
  const { opponent, elo, time, color, rated } = form.value
  const [minutes, increment] =
    time === 'none'
      ? [0, 0]
      : time === 'custom'
        ? [form.value.minutes, form.value.increment]
        : time.split('+').map(Number)
  const settings = { color, initial: minutes! * 60, increment, rated: rated && canBeRated.value }
  if (engine.value) {
    const { game } = await api<{ game: number }>('POST', '/games', { elo, trainer: trainer.value, ...settings })
    open.value = false
    await router.push(`/games/${game}`)
    return
  }
  await api('POST', '/challenges', { user: Number(opponent), ...settings })
  open.value = false
  toast.success(t('challengeSent', friends.value.find((f) => String(f.id) === opponent)?.username ?? ''))
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="max-h-[calc(100dvh-2rem)] overflow-y-auto">
      <form class="grid gap-5" @submit.prevent="submit">
        <DialogHeader>
          <DialogTitle>{{ t('newGame') }}</DialogTitle>
          <DialogDescription>{{ t('newGameText') }}</DialogDescription>
        </DialogHeader>
        <div class="grid gap-2">
          <Label for="opponent">{{ t('opponent') }}</Label>
          <Select v-model="form.opponent">
            <SelectTrigger id="opponent" class="w-full"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem v-for="o in opponents" :key="o.value" :value="o.value">{{ o.label }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div v-if="engine" class="grid gap-2">
          <ChoiceGroup v-model="form.mode" :legend="t('mode')" name="mode" :options="modes" />
          <p v-if="trainer" class="text-xs text-muted-foreground">{{ t('trainerText') }}</p>
        </div>
        <div v-if="engine" class="grid gap-2">
          <div class="flex items-baseline justify-between">
            <Label for="elo">{{ t('strength') }}</Label>
            <output for="elo" class="font-medium tabular-nums">{{ form.elo }} Elo</output>
          </div>
          <input
            id="elo"
            v-model.number="form.elo"
            type="range"
            min="400"
            max="3190"
            step="10"
            class="h-6 w-full accent-primary"
          />
          <p v-if="form.elo < MIN_RATED_ELO" class="text-xs text-muted-foreground">{{ t('strengthGuess') }}</p>
        </div>
        <div class="grid gap-3">
          <ChoiceGroup v-model="form.time" :legend="t('time')" name="time" :options="times" />
          <p v-if="form.time === 'none'" class="text-xs text-muted-foreground">{{ t('noLimitText') }}</p>
          <div v-if="form.time === 'custom'" class="grid grid-cols-2 gap-3">
            <div class="grid gap-2">
              <Label for="minutes">{{ t('minutes') }}</Label>
              <Input id="minutes" v-model.number="form.minutes" type="number" min="1" max="180" required />
            </div>
            <div class="grid gap-2">
              <Label for="increment">{{ t('increment') }}</Label>
              <Input id="increment" v-model.number="form.increment" type="number" min="0" max="180" required />
            </div>
          </div>
        </div>
        <ChoiceGroup v-model="form.color" :legend="t('color')" name="color" :options="colors" />
        <div class="flex items-center justify-between gap-4">
          <div>
            <Label for="rated">{{ t('rated') }}</Label>
            <p class="mt-1 text-xs text-muted-foreground">{{ t('ratedText') }}</p>
          </div>
          <Switch
            id="rated"
            :model-value="form.rated && canBeRated"
            :disabled="!canBeRated"
            @update:model-value="form.rated = $event"
          />
        </div>
        <DialogFooter
          ><Button type="submit" :disabled="busy || !form.opponent">{{
            t(engine ? 'startGame' : 'challenge')
          }}</Button></DialogFooter
        >
      </form>
    </DialogContent>
  </Dialog>
</template>
