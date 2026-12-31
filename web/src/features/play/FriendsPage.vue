<script setup lang="ts">
import { MoreVertical, Swords, User, UserMinus } from '@lucide/vue'
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { toast } from 'vue-sonner'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import EmptyState from '@/components/EmptyState.vue'
import PageHeader from '@/components/PageHeader.vue'
import PageSkeleton from '@/components/PageSkeleton.vue'
import PlayerAvatar from '@/components/PlayerAvatar.vue'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { t } from '@/lib/i18n'
import { lobby } from '@/lib/live'
import { session } from '@/lib/session'
import type { Friend } from '@/lib/types'
import NewGameDialog from './NewGameDialog.vue'

const friends = computed(() => lobby.value?.friends.filter((f) => f.state === 'friend') ?? [])
const requests = computed(() => lobby.value?.friends.filter((f) => f.state !== 'friend') ?? [])

// How someone gets an account here. The settings show invite links to the same people.
const canInvite = computed(() => session.registration !== 'open' && session.user?.role !== 'user')
const newcomers = computed(() => {
  if (session.registration === 'open') return t('friendRegisters', location.host)
  return t(canInvite.value ? 'friendNeedsInvite' : 'friendAsksAdmin')
})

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
  <!-- With space for it, adding someone moves to the side. -->
  <div class="grid grid-cols-[minmax(0,1fr)] gap-x-10 lg:grid-cols-[minmax(0,1fr)_17rem] lg:grid-rows-[auto_1fr]">
    <section v-if="requests.length" class="mb-8">
      <h2 class="mb-3 text-lg font-semibold tracking-tight">{{ t('requests') }}</h2>
      <ul class="divide-y rounded-lg border bg-card">
        <li v-for="f in requests" :key="f.id" class="flex flex-wrap items-center gap-3 px-4 py-3">
          <PlayerAvatar :id="f.id" :name="f.username" />
          <span class="min-w-0 flex-1 basis-40 wrap-anywhere">{{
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

    <aside class="mb-8 max-w-md lg:col-start-2 lg:row-span-2 lg:row-start-1">
      <form @submit.prevent="add">
        <Label for="friend" class="mb-3 text-lg leading-7 font-semibold tracking-tight">{{ t('addFriend') }}</Label>
        <div class="flex gap-2">
          <Input
            id="friend"
            v-model="username"
            class="h-9 bg-card pointer-coarse:h-11"
            required
            maxlength="30"
            autocomplete="off"
            autocapitalize="none"
            spellcheck="false"
            :placeholder="t('friendName')"
          />
          <Button type="submit" :variant="lobby && !lobby.friends.length ? 'default' : 'outline'" :disabled="adding">{{
            t('add')
          }}</Button>
        </div>
      </form>
      <p class="mt-3 text-sm text-muted-foreground">
        {{ newcomers }}
        <RouterLink
          v-if="canInvite"
          to="/settings/invites"
          class="mt-1 block w-fit font-medium text-info underline-offset-4 hover:underline pointer-coarse:py-3"
          >{{ t('createInvite') }}</RouterLink
        >
      </p>
    </aside>

    <section class="lg:row-start-2">
      <h2 v-if="requests.length && friends.length" class="mb-3 text-lg font-semibold tracking-tight">
        {{ t('friends') }}
      </h2>
      <PageSkeleton v-if="!lobby" :rows="1" />
      <EmptyState v-else-if="!friends.length" :title="t('noFriends')" :text="t('noFriendsText')" />
      <ul v-else class="divide-y rounded-lg border bg-card">
        <li v-for="f in friends" :key="f.id" class="flex items-center gap-3 px-4 py-3">
          <PlayerAvatar :id="f.id" :name="f.username" class="size-10 text-lg" />
          <div class="min-w-0 flex-1">
            <RouterLink
              :to="`/users/${f.id}`"
              class="block truncate rounded-sm font-medium outline-none hover:underline focus-visible:ring-2 focus-visible:ring-ring"
              >{{ f.username }}</RouterLink
            >
            <p class="text-sm text-muted-foreground tabular-nums">{{ t('rating') }} {{ f.rating }}</p>
          </div>
          <Button variant="outline" class="max-sm:px-3" @click="challenge(f)"
            ><Swords /> <span class="max-sm:sr-only">{{ t('challenge') }}</span></Button
          >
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
    </section>
  </div>
  <NewGameDialog v-model:open="challenging" :friend="target?.id" />
  <ConfirmDialog
    v-model:open="removing"
    :title="`${t('removeFriend')}: ${target?.username}`"
    :text="t('removeFriendText')"
    :action="t('remove')"
    @confirm="answer(target!, false)"
  />
</template>
