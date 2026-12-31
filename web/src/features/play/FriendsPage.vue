<script setup lang="ts">
import { MoreVertical, Swords, User, UserMinus } from '@lucide/vue'
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { lobby } from '@/lib/live'
import type { Friend } from '@/lib/types'
import NewGameDialog from './NewGameDialog.vue'

const friends = computed(() => lobby.value?.friends.filter((f) => f.state === 'friend') ?? [])
const requests = computed(() => lobby.value?.friends.filter((f) => f.state !== 'friend') ?? [])

const username = ref('')
const [adding, add] = useBusy(async () => {
  await api('POST', '/friends', { username: username.value.trim() })
  username.value = ''
  toast.success(t('requestSent'))
})
const [busy, answer] = useBusy((f: Friend, accept: boolean) =>
  accept ? api('POST', `/friends/${f.id}/accept`) : api('DELETE', `/friends/${f.id}`),
)

const challenging = ref(false)
const removing = ref(false)
const target = ref<Friend>()
function challenge(f: Friend) {
  target.value = f
  challenging.value = true
}
function askToRemove(f: Friend) {
  target.value = f
  removing.value = true
}
</script>

<template>
  <PageHeader :title="t('friends')" />
  <form class="mb-8 max-w-md" @submit.prevent="add">
    <Label for="friend" class="mb-2">{{ t('addFriend') }}</Label>
    <div class="flex gap-2">
      <Input
        id="friend"
        v-model="username"
        required
        maxlength="30"
        autocomplete="off"
        autocapitalize="none"
        spellcheck="false"
        :placeholder="t('friendName')"
      />
      <Button type="submit" :disabled="adding">{{ t('add') }}</Button>
    </div>
  </form>
  <PageSkeleton v-if="!lobby" :rows="1" />
  <template v-else>
    <section v-if="requests.length" class="mb-8">
      <h2 class="mb-3 font-medium">{{ t('requests') }}</h2>
      <ul class="divide-y rounded-lg border bg-card">
        <li v-for="f in requests" :key="f.id" class="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
          <span class="min-w-0 flex-1 basis-56">{{
            t(f.state === 'incoming' ? 'requestFrom' : 'requestTo', f.username)
          }}</span>
          <div class="flex gap-2">
            <Button v-if="f.state === 'incoming'" :disabled="busy" @click="answer(f, true)">{{ t('accept') }}</Button>
            <Button variant="outline" :disabled="busy" @click="answer(f, false)">{{
              t(f.state === 'incoming' ? 'decline' : 'withdraw')
            }}</Button>
          </div>
        </li>
      </ul>
    </section>
    <EmptyState v-if="!friends.length" :title="t('noFriends')" :text="t('noFriendsText')" />
    <ul v-else class="divide-y rounded-lg border bg-card">
      <li v-for="f in friends" :key="f.id" class="flex items-center gap-3 px-4 py-2.5">
        <RouterLink :to="`/users/${f.id}`" class="min-w-0 flex-1 truncate font-medium hover:underline">{{
          f.username
        }}</RouterLink>
        <span class="text-muted-foreground tabular-nums">{{ f.rating }}</span>
        <Button variant="outline" @click="challenge(f)"><Swords /> {{ t('challenge') }}</Button>
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" class="-mr-2" :aria-label="`${f.username}: ${t('more')}`"
              ><MoreVertical
            /></Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-52">
            <DropdownMenuItem as-child
              ><RouterLink :to="`/users/${f.id}`"><User /> {{ t('viewProfile') }}</RouterLink></DropdownMenuItem
            >
            <DropdownMenuItem variant="destructive" @select="askToRemove(f)"
              ><UserMinus /> {{ t('removeFriend') }}</DropdownMenuItem
            >
          </DropdownMenuContent>
        </DropdownMenu>
      </li>
    </ul>
  </template>
  <NewGameDialog v-model:open="challenging" :friend="target?.id" />
  <ConfirmDialog
    v-model:open="removing"
    :title="`${t('removeFriend')}: ${target?.username}`"
    :text="t('removeFriendText')"
    :action="t('remove')"
    @confirm="answer(target!, false)"
  />
</template>
