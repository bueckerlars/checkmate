<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'
import { DialogClose } from 'reka-ui'
import { Button } from '@/components/ui/button'
import { t } from '@/lib/i18n'

const props = withDefaults(defineProps<{
  class?: HTMLAttributes['class']
  showCloseButton?: boolean
}>(), {
  showCloseButton: true,
})
</script>

<template>
  <div
    data-slot="dialog-footer"
    :class="cn('mt-2 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end', props.class)"
  >
    <DialogClose v-if="showCloseButton" as-child>
      <Button type="button" variant="outline">
        {{ t('cancel') }}
      </Button>
    </DialogClose>
    <slot />
  </div>
</template>
