import { api, expect, move, register, test } from './fixtures'

for (const color of ['white', 'black'] as const)
  test(`the choice for a ${color} pawn stands out from its background`, async ({ page }) => {
    await register(page, 'anna')
    const { game } = await api(page, 'POST', '/games', { elo: 1400, color, initial: 0, increment: 0 })
    // Stockfish would not let a pawn through on request.
    const moves = 'h2h4 g7g5 h4g5 h7h6 g5h6 a7a5 h6h7 a5a4 b2b3 a4b3 a2a3 b3c2'.split(' ')
    if (color === 'black') moves.push('a3a4')
    await page.route(`**/api/games/${game}`, async (route) => {
      const response = await route.fetch()
      await route.fulfill({ response, json: { ...(await response.json()), moves } })
    })
    await page.goto(`/games/${game}`)
    await expect(page.getByText('Your turn')).toBeVisible()
    await move(page, color === 'white' ? 'h7g8' : 'c2b1', color)
    const queen = page.getByRole('dialog', { name: 'Choose a piece' }).getByRole('button', { name: 'Queen' })
    await expect(queen).toBeFocused()
    // As on the board: White on a dark square, Black on a light one.
    await expect(queen).toHaveCSS('background-color', color === 'white' ? 'rgb(92, 138, 170)' : 'rgb(232, 238, 242)')
    await page.keyboard.press('Escape')
    await expect(queen).toHaveCount(0)
  })
