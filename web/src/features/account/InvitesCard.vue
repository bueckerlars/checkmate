<script setup lang="ts">
import { Plus } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import CopyField from '@/components/CopyField.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { Card, CardAction, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { api } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { dateText, t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Invite } from '@/lib/types'

const invites = ref<Invite[]>()
const [failed, load] = useLoad(async () => {
  invites.value = await api('GET', '/invites')
})
onMounted(load)

const url = ref('')
const showing = ref(false)
const [busy, create] = useBusy(async () => {
  const { token } = await api<{ token: string }>('POST', '/invites')
  url.value = `${location.origin}/register#invite=${token}`
  showing.value = true
  await load()
})

const target = ref(0)
const revoking = ref(false)
function askToRevoke(id: number) {
  target.value = id
  revoking.value = true
}
async function revoke() {
  try {
    await api('DELETE', `/invites/${target.value}`)
  } finally {
    await load()
  }
}
</script>

<template>
  <Card>
    <CardHeader>
      <CardTitle>{{ t('invites') }}</CardTitle>
      <CardAction
        ><Button variant="outline" :disabled="busy" @click="create"><Plus /> {{ t('newInvite') }}</Button></CardAction
      >
    </CardHeader>
    <CardContent class="grid gap-1">
      <PageSkeleton v-if="!invites" :rows="1" :failed="failed" @retry="load" />
      <p v-else-if="!invites.length" class="text-muted-foreground">{{ t('noInvites') }}</p>
      <div v-for="i in invites" :key="i.id" class="flex items-center justify-between gap-2">
        <div class="min-w-0">
          <p>{{ t('expires', dateText(i.expires_at)) }}, {{ t('usesLeft', i.uses) }}</p>
          <p v-if="i.creator !== session.user?.username" class="truncate text-xs text-muted-foreground">
            {{ t('invitedBy', i.creator) }}
          </p>
        </div>
        <Button variant="ghost" class="-mr-2.5" @click="askToRevoke(i.id)">{{ t('revoke') }}</Button>
      </div>
    </CardContent>
  </Card>
  <Dialog v-model:open="showing">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>{{ t('newInvite') }}</DialogTitle>
        <DialogDescription>{{ t('inviteReady') }} {{ t('linkOnce') }}</DialogDescription>
      </DialogHeader>
      <CopyField :value="url" />
    </DialogContent>
  </Dialog>
  <ConfirmDialog
    v-model:open="revoking"
    :title="t('revokeInvite')"
    :text="t('revokeInviteText')"
    :action="t('revoke')"
    @confirm="revoke"
  />
</template>
