<script setup lang="ts">
/** A piece as on the board, on its own. */
defineProps<{ piece: 'king' | 'queen' | 'rook' | 'bishop' | 'knight' | 'pawn'; color: 'white' | 'black' }>()
</script>

<template>
  <!-- The pictures come with Chessground, which makes them an eighth of a board. -->
  <span aria-hidden="true" class="cg-wrap shrink-0">
    <component :is="'piece'" :class="[piece, color]" style="width: 100%; height: 100%" />
  </span>
</template>
