<script setup lang="ts">
import { Cpu } from '@lucide/vue'
import { computed } from 'vue'

/** The first letter of a name in a color that stays the same. `id` is 0 for Stockfish. */
const props = defineProps<{ id: number; name: string }>()

// White letters are readable on all of them.
const colors = ['#4d7391', '#7a5c99', '#3f7f6b', '#a3543f', '#8a6a1f', '#a04a72', '#54669e', '#5d7a35']
const color = computed(() => (props.id ? colors[props.id % colors.length] : '#3c434b'))
</script>

<template>
  <span
    aria-hidden="true"
    class="inline-flex shrink-0 items-center justify-center rounded-md font-semibold text-white uppercase select-none [:where(&)]:size-9"
    :style="{ backgroundColor: color }"
    ><Cpu v-if="!id" class="size-[55%]" /><template v-else>{{ name.slice(0, 1) }}</template></span
  >
</template>
