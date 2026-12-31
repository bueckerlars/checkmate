<script setup lang="ts">
import { Ban, KeyRound, LockOpen, MoreVertical, Trash2 } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import CopyField from '@/components/CopyField.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { api, loadSession } from '@/lib/api'
import { useBusy, useLoad } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { session } from '@/lib/session'
import type { Member, Registration, Role } from '@/lib/types'

defineProps<{ section: 'registration' | 'users' }>()
const router = useRouter()
const data = ref<{ registration: Registration; invite_days: number; invite_uses: number; users: Member[] }>()
const link = ref({ open: false, title: '', url: '' })
const roles: Role[] = ['user', 'inviter', 'admin']

// One confirmation dialog for all destructive actions on this page.
const confirming = ref(false)
const question = ref({ title: '', text: '', action: '', run: async () => {} })
function ask(title: string, text: string, action: string, run: () => Promise<void>) {
  question.value = { title, text, action, run }
  confirming.value = true
}

const [failed, load] = useLoad(async () => {
  data.value = await api('GET', '/admin')
  session.registration = data.value!.registration // other pages tell how people get an account
})
onMounted(load)

async function change(path: string, body: unknown) {
  try {
    await api('PUT', `/admin${path}`, body)
  } finally {
    await load()
  }
}
const [saving, saveRules] = useBusy(async () => {
  await change('/invites', { days: data.value!.invite_days, uses: data.value!.invite_uses })
  toast.success(t('saved'))
})
async function reset(user: Member) {
  const { token } = await api<{ token: string }>('POST', `/admin/users/${user.id}/reset`)
  link.value = {
    open: true,
    title: `${t('resetLink')}: ${user.username}`,
    url: `${location.origin}/reset#token=${token}`,
  }
}
// Changing my own account can end the session or my admin rights.
async function changeUser(user: Member, method: string, path: string, body?: unknown) {
  await api(method, `/admin/users/${user.id}${path}`, body)
  if (user.id === session.user?.id) {
    await router.push('/')
    await loadSession()
  } else {
    await load()
  }
}
</script>

<template>
  <div v-if="!data" class="p-4"><PageSkeleton :rows="1" :failed="failed" @retry="load" /></div>
  <template v-else-if="section === 'registration'">
    <Card>
      <CardContent class="grid gap-2">
        <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
          <span class="text-base font-semibold">{{ t('registrationText') }}</span>
          <Select :model-value="data.registration" @update:model-value="change('/registration', { mode: $event })">
            <SelectTrigger class="w-48 shrink-0" :aria-label="t('registration')"><SelectValue /></SelectTrigger>
            <SelectContent>
              <SelectItem value="invite">{{ t('inviteOnly') }}</SelectItem>
              <SelectItem value="open">{{ t('open') }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <p class="text-muted-foreground">{{ t(data.registration === 'open' ? 'openText' : 'inviteText') }}</p>
      </CardContent>
    </Card>
    <Card>
      <CardHeader
        ><CardTitle>{{ t('inviteRules') }}</CardTitle></CardHeader
      >
      <CardContent>
        <form class="grid gap-4 sm:grid-cols-[1fr_1fr_auto] sm:items-end" @submit.prevent="saveRules">
          <div class="grid gap-2">
            <Label for="days">{{ t('inviteDays') }}</Label>
            <Input id="days" v-model.number="data.invite_days" type="number" min="1" max="365" required />
          </div>
          <div class="grid gap-2">
            <Label for="uses">{{ t('inviteUses') }}</Label>
            <Input id="uses" v-model.number="data.invite_uses" type="number" min="1" max="100" required />
          </div>
          <Button type="submit" :disabled="saving">{{ t('save') }}</Button>
        </form>
      </CardContent>
    </Card>
  </template>
  <ul v-else class="divide-y text-sm">
    <li v-for="u in data.users" :key="u.id" class="flex items-center gap-3 px-4 py-2.5 sm:px-5">
      <PlayerAvatar :id="u.id" :name="u.username" :class="u.blocked && 'opacity-50'" />
      <div class="min-w-0 flex-1">
        <div class="flex items-center gap-2">
          <p class="truncate font-medium">
            {{ u.username }}
            <span v-if="u.id === session.user?.id" class="font-normal text-muted-foreground">({{ t('you') }})</span>
          </p>
          <Badge v-if="u.blocked" variant="destructive" class="rounded-md">{{ t('blocked') }}</Badge>
        </div>
        <p class="flex gap-3 text-muted-foreground">
          <span class="shrink-0" :class="u.role !== 'user' && 'font-medium text-foreground'">{{
            t(`role_${u.role}`)
          }}</span>
          <span v-if="u.invited_by" class="truncate">{{ t('invitedBy', u.invited_by) }}</span>
        </p>
      </div>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon" class="-mr-2" :aria-label="`${u.username}: ${t('more')}`"
            ><MoreVertical
          /></Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-60">
          <DropdownMenuLabel>{{ t('role') }}</DropdownMenuLabel>
          <DropdownMenuRadioGroup
            :model-value="u.role"
            @update:model-value="changeUser(u, 'PUT', '/role', { role: $event })"
          >
            <DropdownMenuRadioItem v-for="r in roles" :key="r" :value="r">{{ t(`role_${r}`) }}</DropdownMenuRadioItem>
          </DropdownMenuRadioGroup>
          <DropdownMenuSeparator />
          <DropdownMenuItem @select="reset(u)"><KeyRound /> {{ t('resetLink') }}</DropdownMenuItem>
          <DropdownMenuItem v-if="u.blocked" @select="changeUser(u, 'PUT', '/blocked', { blocked: false })"
            ><LockOpen /> {{ t('unblock') }}</DropdownMenuItem
          >
          <DropdownMenuItem
            v-else
            @select="
              ask(`${t('block')}: ${u.username}`, t('blockText'), t('block'), () =>
                changeUser(u, 'PUT', '/blocked', { blocked: true }),
              )
            "
            ><Ban /> {{ t('block') }}</DropdownMenuItem
          >
          <DropdownMenuItem
            variant="destructive"
            @select="
              ask(`${t('deleteUser')}: ${u.username}`, t('deleteUserText'), t('delete'), () =>
                changeUser(u, 'DELETE', ''),
              )
            "
            ><Trash2 /> {{ t('deleteUser') }}</DropdownMenuItem
          >
        </DropdownMenuContent>
      </DropdownMenu>
    </li>
  </ul>
  <Dialog v-model:open="link.open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>{{ link.title }}</DialogTitle>
        <DialogDescription>{{ t('resetLinkText') }} {{ t('linkOnce') }}</DialogDescription>
      </DialogHeader>
      <CopyField :value="link.url" />
    </DialogContent>
  </Dialog>
  <ConfirmDialog
    v-model:open="confirming"
    :title="question.title"
    :text="question.text"
    :action="question.action"
    @confirm="question.run()"
  />
</template>
