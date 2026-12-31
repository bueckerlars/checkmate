<script setup lang="ts">
import { renderSVG } from 'uqr'
import { computed } from 'vue'
import { toast } from 'vue-sonner'
import CopyField from '@/components/CopyField.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Switch } from '@/components/ui/switch'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { locale, t } from '@/lib/i18n'
import { disablePush, enablePush, pushOn, pushProblem } from '@/lib/push'
import { session } from '@/lib/session'
import { noteKinds, type NoteKind, type User } from '@/lib/types'

const [busy, toggle] = useBusy((on: boolean) => (on ? enablePush() : disablePush()))
const [testing, test] = useBusy(async () => {
  await api('POST', '/me/push/test')
  toast.success(t('pushTestSent'))
})

const ntfy = computed(() => session.user?.ntfy ?? '')
const code = computed(() => `data:image/svg+xml,${encodeURIComponent(renderSVG(ntfy.value, { border: 2 }))}`)
const [switching, switchNtfy] = useBusy(async (on: boolean) => {
  session.user = await api<User>(on ? 'PUT' : 'DELETE', '/me/ntfy', on ? { locale: locale.value } : undefined)
})
const [testingNtfy, testNtfy] = useBusy(async () => {
  await api('POST', '/me/ntfy/test')
  toast.success(t('pushTestSent'))
})

const [muting, mute] = useBusy(async (kind: NoteKind, on: boolean) => {
  const kinds = session.user!.muted.filter((k) => k !== kind)
  if (!on) kinds.push(kind)
  await api('PUT', '/me/muted', { kinds })
  session.user!.muted = kinds
})
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('push') }}</CardTitle>
      <CardDescription>{{ t('pushText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
      <p v-if="pushProblem">{{ t(pushProblem) }}</p>
      <template v-else>
        <div class="flex items-center justify-between gap-4">
          <Label for="push" class="flex-1 py-1">{{ t('pushHere') }}</Label>
          <Switch id="push" :model-value="pushOn" :disabled="busy" @update:model-value="toggle" />
        </div>
        <Button v-if="pushOn" variant="outline" class="justify-self-start" :disabled="testing" @click="test">{{
          t('pushTest')
        }}</Button>
      </template>
    </CardContent>
  </Card>
  <Card>
    <CardHeader>
      <CardTitle>ntfy</CardTitle>
      <CardDescription>{{ t('ntfyText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid grid-cols-[minmax(0,1fr)] gap-4">
      <Button
        v-if="!ntfy"
        variant="outline"
        class="justify-self-start"
        :disabled="switching"
        @click="switchNtfy(true)"
        >{{ t('ntfyOn') }}</Button
      >
      <template v-else>
        <div class="flex flex-col gap-4 sm:flex-row">
          <img :src="code" :alt="t('ntfyCode')" class="size-36 shrink-0 rounded-md" />
          <p class="text-muted-foreground">{{ t('ntfySubscribe') }}</p>
        </div>
        <CopyField :value="ntfy" />
        <div class="flex flex-wrap gap-2">
          <Button variant="outline" as-child
            ><a :href="ntfy" target="_blank" rel="noreferrer">{{ t('ntfyOpen') }}</a></Button
          >
          <Button variant="outline" :disabled="testingNtfy" @click="testNtfy">{{ t('pushTest') }}</Button>
          <Button variant="outline" :disabled="switching" @click="switchNtfy(false)">{{ t('ntfyOff') }}</Button>
        </div>
      </template>
    </CardContent>
  </Card>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('events') }}</CardTitle>
      <CardDescription>{{ t('eventsText') }}</CardDescription>
    </CardHeader>
    <CardContent class="grid gap-3 pointer-coarse:gap-5">
      <div v-for="kind in noteKinds" :key="kind" class="flex items-center justify-between gap-4">
        <Label :for="`note-${kind}`" class="flex-1 py-1">{{ t(`note_${kind}`) }}</Label>
        <Switch
          :id="`note-${kind}`"
          :model-value="!session.user?.muted.includes(kind)"
          :disabled="muting"
          @update:model-value="mute(kind, $event)"
        />
      </div>
    </CardContent>
  </Card>
</template>
