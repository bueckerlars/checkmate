<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { errorText, t } from '@/lib/i18n'

defineProps<{ code: string }>()
const retry = () => location.reload()
</script>

<template>
  <main class="mx-auto flex min-h-dvh max-w-sm flex-col justify-center gap-6 p-5">
    <h1 class="flex items-center gap-2.5 text-lg font-semibold">
      <img src="/icon.svg" alt="" class="size-9 rounded-md" /> checkmate
    </h1>
    <p class="text-lg">{{ errorText(code) }}</p>
    <Button size="lg" class="justify-self-start" @click="retry">{{ t('retry') }}</Button>
  </main>
</template>
