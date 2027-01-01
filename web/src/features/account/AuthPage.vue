<script setup lang="ts">
import { KeyRound } from '@lucide/vue'
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { replay } from '@/lib/chess'
import { t } from '@/lib/i18n'
import { localPath } from '@/lib/next'
import { loginWithPasskey, passkeysSupported } from '@/lib/passkeys'
import { session } from '@/lib/session'
import type { User } from '@/lib/types'

const route = useRoute()
const router = useRouter()
const username = ref('')
const password = ref('')

const mode = computed(() => route.path.slice(1) as 'login' | 'register' | 'reset')
const text = computed(() => {
  if (mode.value === 'login') return { title: t('loginTitle'), text: t('loginText'), action: t('login') }
  if (mode.value === 'reset') return { title: t('resetTitle'), text: t('resetText'), action: t('save') }
  return session.registration === 'setup'
    ? { title: t('setupTitle'), text: t('setupText'), action: t('register') }
    : { title: t('register'), text: t('registerText'), action: t('register') }
})

// Invite and reset tokens are in the fragment, which browsers do not send to the
// server, so they never show up in access logs.
const link = computed(() => new URLSearchParams(route.hash.slice(1)))

const [busy, submit] = useBusy(async () => {
  session.user = await api<User>('POST', `/${mode.value}`, {
    username: username.value,
    password: password.value,
    invite: link.value.get('invite') ?? undefined,
    token: link.value.get('token') ?? undefined,
  })
  if (session.registration === 'setup') session.registration = 'invite'
  await enter()
})
const [passkeyBusy, passkeyLogin] = useBusy(async () => {
  const user = await loginWithPasskey()
  if (!user) return
  session.user = user
  await enter()
})
const enter = () =>
  router.replace(
    mode.value === 'register'
      ? { path: '/welcome', query: route.query }
      : mode.value === 'reset'
        ? '/'
        : localPath(route.query.next),
  )

// Morphy's most famous game, two moves before the end.
const opera =
  'e2e4 e7e5 g1f3 d7d6 d2d4 c8g4 d4e5 g4f3 d1f3 d6e5 f1c4 g8f6 f3b3 d8e7 b1c3 c7c6 c1g5 b7b5 c3b5 c6b5 c4b5 b8d7 e1c1 a8d8 d1d7 d8d7 h1d1 e7e6 b5d7 f6d7'
const puzzle = replay(opera.split(' ')).at(-1)!

// Not on touchscreens, where the keyboard would cover half of the page at once.
function focusForm() {
  if (matchMedia('(pointer: fine)').matches)
    document.getElementById(mode.value === 'reset' ? 'password' : 'username')?.focus()
}
onMounted(focusForm)
watch(mode, focusForm, { flush: 'post' })
</script>

<template>
  <div class="grid min-h-dvh lg:grid-cols-2">
    <figure class="hidden flex-col items-center justify-center bg-sidebar p-10 text-sidebar-foreground lg:flex">
      <div class="w-full max-w-[min(34rem,calc(100dvh-10rem))]">
        <ChessBoard :position="puzzle" orientation="white" still class="overflow-hidden rounded-md" />
        <figcaption class="mt-4">{{ t('puzzle') }}</figcaption>
      </div>
    </figure>
    <main class="flex flex-col items-center px-5 py-10 sm:justify-center">
      <div class="w-full max-w-sm">
        <div class="mb-10 flex items-center gap-2.5 text-lg font-semibold">
          <img src="/icon.svg" alt="" class="size-9 rounded-md" /> checkmate
        </div>
        <h1 class="text-3xl font-semibold tracking-tight">{{ text.title }}</h1>
        <p class="mt-1.5 mb-7 text-muted-foreground">{{ text.text }}</p>
        <form class="grid gap-5" @submit.prevent="submit">
          <div v-if="mode !== 'reset'" class="grid gap-2">
            <Label for="username">{{ t('username') }}</Label>
            <Input
              id="username"
              v-model="username"
              class="h-11 bg-card md:text-base"
              required
              autocomplete="username"
              autocapitalize="none"
              spellcheck="false"
              :pattern="mode === 'register' ? '[A-Za-z0-9._\\-]{2,30}' : undefined"
              :title="t('usernameHint')"
            />
            <p v-if="mode === 'register'" class="text-sm text-muted-foreground">{{ t('usernameHint') }}</p>
          </div>
          <div class="grid gap-2">
            <Label for="password">{{ t('password') }}</Label>
            <Input
              id="password"
              v-model="password"
              class="h-11 bg-card md:text-base"
              type="password"
              required
              :minlength="mode === 'login' ? undefined : 8"
              :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            />
            <p v-if="mode !== 'login'" class="text-sm text-muted-foreground">{{ t('passwordHint') }}</p>
          </div>
          <Button type="submit" size="lg" :disabled="busy || passkeyBusy">{{ text.action }}</Button>
          <Button
            v-if="mode === 'login' && passkeysSupported"
            type="button"
            variant="outline"
            size="lg"
            :disabled="busy || passkeyBusy"
            @click="passkeyLogin"
            ><KeyRound /> {{ t('passkeyLogin') }}</Button
          >
        </form>
        <p v-if="mode === 'login' && session.registration === 'open'" class="mt-6 text-sm text-muted-foreground">
          {{ t('noAccount') }}
          <RouterLink
            :to="{ path: '/register', query: route.query, hash: route.hash }"
            class="font-medium text-info underline-offset-4 hover:underline pointer-coarse:inline-block pointer-coarse:py-2"
            >{{ t('register') }}</RouterLink
          >
        </p>
        <p v-if="mode === 'register' && session.registration !== 'setup'" class="mt-6 text-sm text-muted-foreground">
          {{ t('haveAccount') }}
          <RouterLink
            :to="{ path: '/login', query: route.query, hash: route.hash }"
            class="font-medium text-info underline-offset-4 hover:underline pointer-coarse:inline-block pointer-coarse:py-2"
            >{{ t('login') }}</RouterLink
          >
        </p>
      </div>
    </main>
  </div>
</template>
