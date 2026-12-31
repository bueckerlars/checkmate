import { act, expect, expectLast, move, register, test } from './fixtures'

test('imports a PGN and plays on from one of its positions', async ({ page }) => {
  await register(page, 'anna')
  await page.getByRole('link', { name: 'Import a position' }).click()
  await page.getByLabel('PGN', { exact: true }).fill('1. e4 e5 2. nonsense')
  await page.getByRole('button', { name: 'Analyse' }).click()
  await expect(page.getByRole('alert')).toContainText('cannot be read')
  await page
    .getByLabel('Or open a file')
    .setInputFiles({ name: 'game.pgn', mimeType: 'text/plain', buffer: Buffer.from('[White "x"]\n\n1. f3 {bad} e5 2. g4 Qh4# 0-1') }) // prettier-ignore
  await expect(page.getByLabel('PGN', { exact: true })).toHaveValue(/Qh4#/)
  await page.getByRole('button', { name: 'Analyse' }).click()

  await expect(page.getByRole('columnheader', { name: 'Blunder' })).toBeVisible({ timeout: 30_000 })
  await expectLast(page, 'Qh4#')
  await expect(page.getByRole('img', { name: 'Evaluation: #' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'With the trainer' })).toHaveCount(0) // nobody can go on after mate
  await page.getByRole('region', { name: 'Moves' }).getByRole('button', { name: 'e5' }).click()
  await page.getByRole('link', { name: 'With the trainer' }).click()

  await expect(page.getByText('White to move.')).toBeVisible()
  await expect(page.getByRole('switch', { name: 'Rated' })).toBeDisabled()
  await page.getByText('No limit', { exact: true }).click()
  await page.getByRole('group', { name: 'Your color' }).getByText('White').click()
  await page.getByRole('button', { name: 'Start training' }).click()
  const trainer = page.getByRole('region', { name: 'Trainer mode' })
  await expect(trainer).toContainText('Your moves are judged here.')
  await move(page, 'e2e4', 'white')
  await expect(trainer).toContainText(/2\. e4.*(Best|Good|Great|Inaccuracy)/)
  await expect(page.getByRole('region', { name: 'Moves' }).getByRole('listitem').getByRole('button')).toHaveCount(2)

  await page.goto('/games')
  await page.getByRole('link', { name: /Imported/ }).click()
  await expect(page).toHaveURL(/\/games\/1$/)
})

test('goes on from a position in which Black moves', async ({ page }) => {
  await register(page, 'anna')
  await page.goto('/games/import')
  await page
    .getByLabel('PGN', { exact: true })
    .fill('[SetUp "1"]\n[FEN "4k3/8/8/8/8/8/4P3/4K3 b - - 0 30"]\n\n30... Kd7 31. e4 *')
  await page.getByRole('button', { name: 'Analyse' }).click()
  const moves = page.getByRole('region', { name: 'Moves' })
  await expect(moves).toContainText(/30\.\s*…\s*Kd7\s*31\.\s*e4/)
  await expect(page.getByRole('region', { name: 'Analysis' })).toContainText('31. e4', { timeout: 30_000 })
  await moves.getByRole('button', { name: 'Kd7' }).click()
  await page.getByRole('link', { name: 'Against Stockfish' }).click()
  await page.getByText('No limit', { exact: true }).click()
  await page.getByRole('group', { name: 'Your color' }).getByText('Black').click()
  await page.getByRole('button', { name: 'Start game' }).click()
  await expect(moves).toContainText('31.') // Stockfish begins
  await expect(page.getByText('Your turn', { exact: true })).toBeVisible()
  await act(page, 'Abort')
  await expect(page.getByText('Game aborted')).toBeVisible()
})

test('a position that is checkmate already is shown as such', async ({ page }) => {
  await register(page, 'anna')
  await page.goto('/games/import')
  await page
    .getByLabel('PGN', { exact: true })
    .fill('[SetUp "1"]\n[FEN "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3"]\n\n*')
  await page.getByRole('button', { name: 'Analyse' }).click()
  await expect(page.getByRole('img', { name: 'Evaluation: #' })).toBeVisible({ timeout: 30_000 })
  await expect(page.getByRole('region', { name: 'Analysis' })).toContainText('At the start: #')
})
