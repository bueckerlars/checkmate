<script setup lang="ts" generic="T extends string | number">
/** A few choices next to each other, of which one is active. Native radio buttons bring the keyboard along. */
defineProps<{ legend: string; name: string; options: { value: T; label: string }[] }>()
const chosen = defineModel<T>({ required: true })
</script>

<template>
  <fieldset class="min-w-0">
    <legend class="mb-2 text-sm font-medium">{{ legend }}</legend>
    <div class="flex flex-wrap gap-1.5">
      <label
        v-for="o in options"
        :key="o.value"
        class="cursor-pointer rounded-md border bg-background px-3 py-1.5 text-sm tabular-nums hover:bg-accent has-checked:border-primary has-checked:bg-primary has-checked:text-primary-foreground has-focus-visible:ring-2 has-focus-visible:ring-ring has-focus-visible:ring-offset-2"
      >
        <input v-model="chosen" type="radio" :name="name" :value="o.value" class="sr-only" />{{ o.label }}
      </label>
    </div>
  </fieldset>
</template>
