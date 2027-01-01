<script setup lang="ts">
import ChessPiece from '@/components/ChessPiece.vue'
import ChoiceCell from '@/components/ChoiceCell.vue'
import { Card, CardContent } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { locale, t } from '@/lib/i18n'
import { board, boards, pieces, pieceSets } from '@/lib/look'
import { theme } from '@/lib/theme'

const themeChoice = theme.store
</script>

<template>
  <Card>
    <CardContent class="grid gap-4">
      <div class="flex items-center justify-between gap-4">
        <Label for="language">{{ t('language') }}</Label>
        <Select v-model="locale">
          <SelectTrigger id="language" class="w-36"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="en">English</SelectItem>
            <SelectItem value="de">Deutsch</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="flex items-center justify-between gap-4">
        <Label for="theme">{{ t('theme') }}</Label>
        <Select v-model="themeChoice">
          <SelectTrigger id="theme" class="w-36"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="auto">{{ t('system') }}</SelectItem>
            <SelectItem value="light">{{ t('light') }}</SelectItem>
            <SelectItem value="dark">{{ t('dark') }}</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <fieldset>
        <legend class="mb-2 text-sm font-medium">{{ t('boardLook') }}</legend>
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
          <ChoiceCell v-for="b in boards" :key="b" v-model="board" name="board" :value="b">
            <span class="grid w-full gap-1.5 p-2" :data-board="b">
              <span class="grid grid-cols-2 overflow-hidden rounded-sm">
                <ChessPiece piece="king" color="black" class="look-square bg-board-light" />
                <ChessPiece piece="king" color="white" class="look-square bg-board-dark" />
              </span>
              {{ t(`board_${b}`) }}
            </span>
          </ChoiceCell>
        </div>
      </fieldset>
      <fieldset>
        <legend class="mb-2 text-sm font-medium">{{ t('pieceLook') }}</legend>
        <div class="grid grid-cols-2 gap-2 sm:grid-cols-3">
          <ChoiceCell v-for="(name, p) in pieceSets" :key="p" v-model="pieces" name="pieces" :value="p">
            <span class="grid w-full gap-1.5 p-2" :data-pieces="p">
              <span class="grid grid-cols-3 overflow-hidden rounded-sm">
                <ChessPiece piece="queen" color="white" class="look-square bg-board-dark" />
                <ChessPiece piece="knight" color="black" class="look-square bg-board-light" />
                <ChessPiece piece="pawn" color="white" class="look-square bg-board-dark" />
              </span>
              {{ name || t('classicPieces') }}
            </span>
          </ChoiceCell>
        </div>
      </fieldset>
      <p class="text-sm text-muted-foreground">{{ t('lookDevice') }}</p>
    </CardContent>
  </Card>
</template>

<style scoped>
@reference '../../style.css';
.look-square {
  @apply aspect-square;
  background-image: var(--board-grain);
  background-size: 400%;
}
</style>
