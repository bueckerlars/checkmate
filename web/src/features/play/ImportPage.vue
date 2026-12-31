<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import PageHeader from '@/components/PageHeader.vue'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import { api } from '@/lib/api'
import { useBusy } from '@/lib/busy'
import { readPgn } from '@/lib/chess'
import { t } from '@/lib/i18n'

const router = useRouter()
const pgn = ref('')
const wrong = ref(false)
watch(pgn, () => (wrong.value = false))

async function open(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0]
  if (file) pgn.value = await file.text()
}
const [busy, submit] = useBusy(async () => {
  const read = readPgn(pgn.value)
  wrong.value = !read
  if (!read) return
  const { game } = await api<{ game: number }>('POST', '/games/import', read)
  await router.replace(`/games/${game}`)
})
</script>

<template>
  <PageHeader :title="t('importPgn')" :subtitle="t('importText')" back="/" />
  <form class="grid max-w-2xl gap-5" @submit.prevent="submit">
    <div class="grid gap-2">
      <Label for="pgn">PGN</Label>
      <textarea
        id="pgn"
        v-model="pgn"
        rows="12"
        required
        spellcheck="false"
        autocapitalize="none"
        class="w-full rounded-lg border border-input bg-transparent px-2.5 py-2 font-mono text-base outline-none focus-visible:border-ring focus-visible:ring-3 focus-visible:ring-ring/50 aria-invalid:border-destructive md:text-sm dark:bg-input/30"
        placeholder="1. e4 e5 2. Nf3 Nc6"
        :aria-invalid="wrong || undefined"
        aria-describedby="pgn-error"
      />
      <p v-if="wrong" id="pgn-error" role="alert" class="text-sm text-destructive">{{ t('pgnWrong') }}</p>
    </div>
    <div class="grid gap-2">
      <Label for="file">{{ t('pgnFile') }}</Label>
      <input
        id="file"
        type="file"
        accept=".pgn,.txt"
        class="min-w-0 rounded-md text-sm text-muted-foreground outline-none file:mr-3 file:h-9 file:cursor-pointer file:rounded-md file:border-0 file:bg-secondary file:px-3 file:font-medium file:text-secondary-foreground focus-visible:ring-2 focus-visible:ring-ring"
        @change="open"
      />
    </div>
    <Button type="submit" size="lg" class="sm:justify-self-start" :disabled="busy">{{ t('analyse') }}</Button>
  </form>
</template>
