<script setup lang="ts">
import { t } from '@/lib/i18n'
import type { Mark } from '@/lib/types'
import { markImage } from './marks'

/** `named` if the name stands next to it. */
defineProps<{ mark: Mark; named?: boolean }>()
</script>

<template>
  <img :src="markImage(mark)" :alt="named ? '' : t(mark)" :title="named ? undefined : t(mark)" class="shrink-0" />
</template>
