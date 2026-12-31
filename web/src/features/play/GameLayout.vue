<script setup lang="ts">
/** The board with one panel for everything else: before a game its settings, then the moves. */
defineProps<{
  /** On phones, leaves room below for what matters more than the board. */
  small?: boolean
}>()
</script>

<template>
  <div
    class="grid grid-cols-[minmax(0,1fr)] justify-center gap-x-6 gap-y-2 max-md:-mt-3 lg:grid-cols-[minmax(0,max(20rem,calc(100dvh-10.5rem)))_var(--panel)] lg:[--panel:20rem] xl:[--panel:22rem] min-[90rem]:[--panel:24rem]"
  >
    <!-- As large as the window allows, so that the board and both clocks are visible together. -->
    <div class="max-md:-mx-4">
      <div
        class="mx-auto w-full max-w-[max(17rem,calc(100dvh-14rem))] lg:max-w-none"
        :class="small && 'max-md:max-w-64'"
      >
        <slot name="board" />
      </div>
    </div>
    <div class="relative min-w-0 lg:min-h-[min(42rem,calc(100dvh-4rem))]">
      <!-- One surface as high as the board and both players. Below the board, the controls come first. -->
      <div
        class="mx-auto flex max-w-[max(24rem,calc(100dvh-14rem))] flex-col gap-2 lg:absolute lg:inset-0 lg:max-w-none lg:gap-0 lg:overflow-hidden lg:rounded-lg lg:border lg:bg-card"
      >
        <slot />
      </div>
    </div>
  </div>
</template>
