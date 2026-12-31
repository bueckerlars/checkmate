<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import ChessBoard from '@/components/ChessBoard.vue'
import { controlText, myTurn, opponentOf, playerName, replay } from '@/lib/chess'
import { t } from '@/lib/i18n'
import type { Game } from '@/lib/types'

const props = defineProps<{ game: Game }>()
const position = computed(() => replay(props.game.moves).at(-1)!)
const name = computed(() => playerName(props.game, opponentOf(props.game)))
</script>

<template>
  <RouterLink
    :to="`/games/${game.id}`"
    class="group min-w-0 rounded-md outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-4 focus-visible:ring-offset-background"
  >
    <ChessBoard
      :position="position"
      :orientation="game.me || 'white'"
      still
      class="overflow-hidden rounded-md"
      :class="myTurn(game) && 'ring-3 ring-primary'"
    />
    <p class="mt-2 truncate font-medium group-hover:underline">{{ name }}</p>
    <p class="text-sm" :class="myTurn(game) ? 'font-medium text-primary' : 'text-muted-foreground'">
      {{ myTurn(game) ? t('yourTurn') : t('theirTurn', name) }}
    </p>
    <p class="text-sm text-muted-foreground">{{ controlText(game) }}, {{ t(game.rated ? 'rated' : 'unrated') }}</p>
  </RouterLink>
</template>
