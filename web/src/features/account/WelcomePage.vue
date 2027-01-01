<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ChessPiece from '@/components/ChessPiece.vue'
import { Button } from '@/components/ui/button'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { localPath } from '@/lib/next'
import { pushOn, pushProblem } from '@/lib/push'
import { session } from '@/lib/session'
import { onboardingSteps, type OnboardingStep, type User } from '@/lib/types'
import AppearanceCard from './AppearanceCard.vue'
import PushCard from './PushCard.vue'

const route = useRoute()
const router = useRouter()
const step = computed(() => route.params.step as OnboardingStep) // the router only lets known ones through
const index = computed(() => onboardingSteps.indexOf(step.value))

const features = computed(() =>
  (
    [
      { id: 'friends', piece: 'king', color: 'white', engine: false },
      { id: 'engine', piece: 'queen', color: 'black', engine: true },
      { id: 'analysis', piece: 'bishop', color: 'white', engine: true },
      { id: 'arrows', piece: 'knight', color: 'black', engine: false },
      { id: 'import', piece: 'rook', color: 'white', engine: true },
    ] as const
  ).filter((f) => session.engine || !f.engine),
)

function leave() {
  const path = localPath(route.query.next)
  return router.replace(path.startsWith('/welcome') ? '/' : path)
}
const [busy, goOn] = useBusy(async () => {
  const next = onboardingSteps[index.value + 1]
  // After going back, the later step stays the open one.
  if (session.user!.onboarding === step.value)
    session.user = await api<User>('PUT', '/me/onboarding', { step: next ?? '' })
  await (next ? router.push({ path: `/welcome/${next}`, query: route.query }) : leave())
})

// Screen readers stay on the button unless the new heading takes focus.
const heading = useTemplateRef('heading')
watch(step, () => heading.value?.focus(), { flush: 'post' })
</script>

<template>
  <main
    class="mx-auto flex min-h-dvh max-w-2xl flex-col px-4 pt-[max(1.25rem,env(safe-area-inset-top))] pb-[env(safe-area-inset-bottom)] sm:px-8"
  >
    <div class="mb-8 flex items-center justify-between gap-4">
      <div class="flex items-center gap-2.5 text-lg font-semibold">
        <img src="/icon.svg" alt="" class="size-9 rounded-md" /> checkmate
      </div>
      <Button variant="ghost" @click="leave">{{ t('welcomeLater') }}</Button>
    </div>
    <p class="text-sm text-muted-foreground">{{ t('welcomeStep', index + 1, onboardingSteps.length) }}</p>
    <h1 ref="heading" tabindex="-1" class="mt-1 text-3xl font-semibold tracking-tight text-balance outline-none">
      {{ t(`welcome_${step}`) }}
    </h1>
    <p class="mt-1.5 mb-6 text-muted-foreground">{{ t(`welcomeText_${step}`) }}</p>

    <ul v-if="step === 'features'" class="grid gap-5">
      <li v-for="f in features" :key="f.id" class="flex items-center gap-4">
        <ChessPiece
          :piece="f.piece"
          :color="f.color"
          class="size-12 shrink-0 rounded-md"
          :class="f.color === 'white' ? 'bg-board-dark' : 'bg-board-light'"
        />
        <div class="min-w-0">
          <h2 class="font-semibold">{{ t(`feature_${f.id}`) }}</h2>
          <p class="mt-0.5 text-sm text-muted-foreground">{{ t(`featureText_${f.id}`) }}</p>
        </div>
      </li>
    </ul>
    <template v-else-if="step === 'notifications'">
      <div class="rounded-lg border bg-card"><PushCard /></div>
      <p v-if="pushProblem === 'pushNeedsHomeScreen'" class="mt-4 text-sm">{{ t('welcomeHomeScreen') }}</p>
      <p class="mt-4 text-sm text-muted-foreground">{{ t('welcomeNtfy') }}</p>
    </template>
    <div v-else class="rounded-lg border bg-card"><AppearanceCard /></div>

    <div class="sticky bottom-0 z-10 mt-auto bg-background py-4">
      <Button size="lg" class="w-full" :disabled="busy" @click="goOn">{{
        t(step === 'style' ? 'welcomeDone' : step === 'notifications' && !pushOn ? 'welcomeSkip' : 'welcomeNext')
      }}</Button>
    </div>
  </main>
</template>
