<script setup lang="ts" generic="T extends string">
/** One of several choices in a fieldset. The native radio button brings the keyboard along. */
defineProps<{ name: string; value: T }>()
const chosen = defineModel<T>({ required: true })
</script>

<template>
  <label
    class="relative flex min-h-12 min-w-0 cursor-pointer items-center rounded-md border border-input text-sm outline-ring hover:bg-accent has-checked:border-info has-checked:bg-info/10 has-checked:ring-1 has-checked:ring-info has-focus-visible:outline-2 has-focus-visible:outline-offset-2"
  >
    <input v-model="chosen" type="radio" :name="name" :value="value" class="sr-only" />
    <slot />
  </label>
</template>
