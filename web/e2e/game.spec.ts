import { act, api, drag, expect, expectLast, friends, move, register, square, startGame, test } from './fixtures'

test('two friends play a game from the challenge to the analysis', async ({
  page,
  browser,
  baseURL,
  contextOptions,
  isMobile,
}) => {
  const { other } = await friends(page, browser, baseURL, contextOptions)

  await page.goto('/')
  await page.getByRole('link', { name: 'Play a friend' }).click()
  await expect(page.getByRole('radio', { name: 'ben 1200' })).toBeChecked()
  await page.getByText('5+0', { exact: true }).click()
  await page.getByRole('group', { name: 'Your color' }).getByText('White').click()
  await page.getByRole('button', { name: 'Challenge ben' }).click()
  await expect(page.getByText('Waiting for ben')).toBeVisible()

  await expect(other.getByText('anna challenges you')).toBeVisible()
  await expect(other.getByText('5+0, Rated, You play Black')).toBeVisible()
  await other.getByRole('button', { name: 'Accept' }).click()
  await expect(page).toHaveURL(/\/games\/\d+$/) // on its own
  await expect(other).toHaveURL(/\/games\/\d+$/)

  await move(page, 'f2f3', 'white')
  await expectLast(other, 'f3')
  await move(other, 'e7e5', 'black')
  await expectLast(page, 'e5')

  await other.getByRole('button', { name: 'Chat' }).click()
  await other.getByLabel('Write a message').fill('Are you sure?')
  await other.getByRole('button', { name: 'Send' }).click()
  // On a phone the chat is below the moves and may be in view already.
  if (!isMobile) {
    await other.getByRole('button', { name: 'Moves' }).click()
    await page.getByRole('button', { name: 'Chat, 1 new' }).click()
  }
  await expect(page.getByText('Are you sure?')).toBeVisible()
  await expect(page.getByRole('button', { name: 'Chat', exact: true })).toBeVisible() // nothing new any more
  if (!isMobile) await page.getByRole('button', { name: 'Moves' }).click()

  await move(page, 'g2g4', 'white')
  await expectLast(other, 'g4')
  await move(other, 'd8h4', 'black')
  await expect(other.getByText('You won by checkmate')).toBeVisible()
  await expect(page.getByText('You lost by checkmate')).toBeVisible()
  await expect(page.locator('main [data-mark=mate]')).toHaveCount(1)
  await expect(page.locator('main [data-mark=won]')).toHaveCount(1)
  await expect(page.locator('main [data-mark=check]')).toHaveCount(0)
  await expect(page.getByText('(-20)')).toBeVisible()

  // The announcement covers the board only until it has been read.
  const announcement = page.getByRole('region', { name: 'Result' })
  await expect(announcement).toContainText('1180')
  await expect(announcement.getByRole('button', { name: 'Rematch' })).toBeVisible()
  await expect(announcement.getByRole('link', { name: 'Main menu' })).toBeVisible()
  await announcement.getByRole('button', { name: 'Game review' }).click()
  await expect(announcement).toHaveCount(0)
  await page.reload()
  await expect(page.getByText('You lost by checkmate')).toBeVisible()
  await expect(announcement).toHaveCount(0)

  // The message leads back to its position.
  await page.getByRole('button', { name: 'Chat' }).click()
  await page.getByRole('button', { name: 'At 1… e5' }).click()
  if (!isMobile) await page.getByRole('button', { name: 'Analysis' }).click()
  await expect(page.getByRole('button', { name: 'e5', exact: true })).toHaveAttribute('aria-current', 'true')

  await expect(page.getByRole('columnheader', { name: 'Blunder' })).toBeVisible({ timeout: 30_000 })
  await expect(page.getByRole('definition').filter({ hasText: /^anna\s*\d+ %\s*ben\s*\d+ %$/ })).toBeVisible()
  await page.getByRole('button', { name: /^g4/ }).click()
  await expect(page.getByText('Blunder. ')).toBeVisible()

  await page.getByRole('button', { name: 'Rematch' }).click()
  await other.goto('/')
  await other.getByRole('button', { name: 'Accept' }).click()
  await expect(page.getByText('Your turn').or(page.getByText('ben to move'))).toBeVisible()

  await page.goto('/games')
  await expect(
    page.getByRole('link', {
      name: /ben.*Lost by checkmate.*−20.*White.*5\+0|ben.*Lost by checkmate.*White.*5\+0, Rated.*2 moves.*−20/,
    }),
  ).toBeVisible()
  await expect(page.getByRole('main').getByText('1180', { exact: true })).toBeVisible()
  await expect(page.getByRole('slider', { name: 'Rating over time' })).toHaveAttribute('aria-valuetext', /^1180 on /)
  // Someone else's games are told from their side.
  await other.goto('/friends')
  await other.getByRole('link', { name: 'anna' }).click()
  await expect(other.getByRole('link', { name: /ben.*Lost by checkmate/ })).toBeVisible()
})

test('the review explains good moves and mistakes', async ({ page, browser, baseURL }) => {
  const { other, otherId } = await friends(page, browser, baseURL)
  const game = await startGame(page, other, otherId)
  const both = [page, other]
  const line = ['b1c3', 'b8c6', 'c3b5', 'h7h6', 'b5c7', 'd8c7', 'e2e4', 'c7h2', 'h1h2']
  for (const [i, m] of line.entries()) await api(both[i % 2]!, 'POST', `/games/${game}/moves`, { move: m, ply: i })
  await api(other, 'POST', `/games/${game}/resign`)
  await page.goto(`/games/${game}`)
  await other.goto(`/games/${game}`)

  // White is led to the own mistake and sees nothing about the moves of Black.
  await expect(page.getByRole('columnheader', { name: 'Blunder' })).toBeVisible({ timeout: 30_000 })
  await page.getByRole('button', { name: 'Game review' }).click()
  const mine = page.getByRole('region', { name: 'Game review' })
  await expect(mine).toContainText(/Mistake|Blunder/) // which one comes first is a close call for the engine
  const dots = mine.locator('svg[role=img] circle')
  await expect(dots.first()).toBeVisible()
  await page.getByRole('button', { name: /^Qxh2/ }).click()
  await expect(mine).toContainText('4… Qxh2')
  await expect(mine).not.toContainText('Blunder')
  await expect(page.locator('main [data-mark]')).toHaveCount(0)
  await expect(page.getByRole('button', { name: 'Qxh2', exact: true })).toBeVisible() // without a mark
  await expect(mine.getByRole('button', { name: 'Show the best move' })).toHaveCount(0)
  await dots.first().click()
  await expect(mine).toContainText(/Mistake|Blunder/)

  await other.getByRole('button', { name: 'Game review' }).click()
  const review = other.getByRole('region', { name: 'Game review' })
  await other.getByRole('button', { name: /^Qxh2/ }).click()
  await expect(review).toContainText('Blunder')
  await review.getByRole('button', { name: 'Show the best move' }).click()
  await expect(review).toContainText('instead of Qxh2')
  await expect(other.locator('main .cg-shapes [stroke="#003088"]')).toHaveCount(1)
  await review.getByRole('button', { name: 'Play it' }).click()
  await expect(review).toContainText(/4… \S+/)
  await other.waitForTimeout(2000)
  await expect(review).not.toContainText('5. ') // only one move, until I ask for more
  await review.getByRole('button', { name: 'Continue' }).click()
  await review.getByRole('button', { name: 'Continue' }).click()
  await expect(review).toContainText(/4… \S+ 5\. \S+ \S+/)
  await review.getByRole('button', { name: 'Got it' }).click()
  await expect(review).toContainText('4… Qxh2') // the real game again, and nothing more to see
  await expect(review.getByRole('button', { name: 'Rematch' })).toBeVisible({ timeout: 30_000 })
  await review.getByRole('button', { name: 'Back to the game' }).click()
  await expect(review).toHaveCount(0)
  await other.getByRole('button', { name: 'Game review' }).click()
  await expect(review).toBeVisible()
  await other.keyboard.press('Escape')
  await expect(review).toHaveCount(0)
  await mine.getByRole('link', { name: 'Main menu' }).click()
  await expect(page).toHaveURL('/')
})

test('a double tap at the end of the review does not ask for a rematch', async ({ page, browser, baseURL }) => {
  const { other, otherId } = await friends(page, browser, baseURL)
  const game = await startGame(page, other, otherId)
  const both = [page, other]
  // The last highlight of White is the fork on c7.
  const line = ['b1c3', 'e7e5', 'c3d5', 'd8h4', 'd5c7', 'e8d8', 'c7a8']
  for (const [i, m] of line.entries()) await api(both[i % 2]!, 'POST', `/games/${game}/moves`, { move: m, ply: i })
  await api(other, 'POST', `/games/${game}/resign`)
  await page.goto(`/games/${game}`)
  await expect(page.getByRole('columnheader', { name: 'Blunder' })).toBeVisible({ timeout: 30_000 })
  await page.getByRole('button', { name: 'Game review' }).click()
  const review = page.getByRole('region', { name: 'Game review' })
  await page.getByRole('button', { name: /^Nd5/ }).click()
  await review.getByRole('button', { name: 'Continue' }).dblclick()
  await expect(review).toContainText('Fork: attacks')
  await page.waitForTimeout(700)
  await expect(review.getByText('Waiting for ben')).toHaveCount(0)
  await review.getByRole('button', { name: 'Rematch' }).click() // works after a moment
  await expect(review.getByText('Waiting for ben')).toBeVisible()
})

test('plays against Stockfish', async ({ page }) => {
  await register(page, 'anna')
  await page.getByRole('link', { name: 'Play Stockfish' }).click()
  await page.getByRole('slider', { name: 'Strength' }).fill('800')
  await expect(page.getByText('Casual player')).toBeVisible()
  await expect(page.getByText('the strength is an estimate')).toBeVisible()
  await page.getByText('No limit', { exact: true }).click()
  await page.getByRole('group', { name: 'Your color' }).getByText('White').click()
  await page.getByRole('button', { name: 'Start game' }).click()

  await page.getByLabel('Enter a move').fill('e5')
  await page.getByRole('button', { name: 'Play move' }).click()
  await expect(page.getByRole('alert')).toHaveText('This move is not possible.')
  await page.getByLabel('Enter a move').fill('e4')
  await page.getByRole('button', { name: 'Play move' }).click()
  await expect(page.getByRole('region', { name: 'Moves' }).getByRole('listitem').getByRole('button')).toHaveCount(2)

  await act(page, 'Resign')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Resign' }).click()
  await expect(page.getByText('You lost by resignation')).toBeVisible()
  const download = page.waitForEvent('download')
  await page.getByRole('region', { name: 'Result' }).getByRole('button', { name: 'Game review' }).click()
  await act(page, 'Download PGN')
  expect((await download).suggestedFilename()).toBe('checkmate-1.pgn')

  // The same again with one click.
  await page.goto('/')
  await page.getByRole('button', { name: 'Stockfish 800, No limit Like last time, Not rated, You play White' }).click()
  await expect(page).toHaveURL(/\/games\/2$/)
})

test('a new game is set up next to its board', async ({ page, browser, baseURL }) => {
  const { other } = await friends(page, browser, baseURL)
  await page.goto('/')
  await page.getByRole('link', { name: 'Play a friend' }).click()
  await expect(page).toHaveURL('/games/new/friend')
  await page.getByText('3+2', { exact: true }).click()
  await expect(page.getByRole('timer')).toHaveText(['3:00', '3:00'])
  await page.getByRole('group', { name: 'Your color' }).getByText('Black').click()
  await expect(page.locator('main .orientation-black')).toBeVisible()
  await page.getByText('No limit', { exact: true }).click()
  await expect(page.getByRole('timer')).toHaveCount(0)

  // Taken back, refused and accepted.
  const send = page.getByRole('button', { name: 'Challenge ben' })
  await send.click()
  await page.getByRole('button', { name: 'Take back' }).click()
  await expect(page.getByRole('alert')).toHaveCount(0)
  await send.click()
  await expect(page.getByText('Waiting for ben')).toBeVisible()
  await other.goto('/')
  await other.getByRole('button', { name: 'Decline' }).click()
  await expect(page.getByRole('alert')).toHaveText('The challenge was not accepted.')
  await send.click()
  await other.getByRole('button', { name: 'Accept' }).click()
  await expect(page).toHaveURL(/\/games\/1$/)
  await expect(page.getByText('ben to move')).toBeVisible() // White begins
  await page.goBack()
  await expect(page).toHaveURL('/')
})

test('finds one of many friends', async ({ page, browser, baseURL }) => {
  const { otherId } = await friends(page, browser, baseURL)
  await page.route('**/api/lobby', async (route) => {
    const response = await route.fetch()
    const lobby = await response.json()
    const more = Array.from({ length: 30 }, (_, i) => ({ id: 100 + i, username: `friend${i}`, rating: 1200, state: 'friend' })) // prettier-ignore
    await route.fulfill({ response, json: { ...lobby, friends: [...more, ...lobby.friends] } })
  })
  await page.goto('/friends')
  await page.getByRole('listitem').filter({ hasText: 'ben' }).getByRole('link', { name: 'Challenge' }).click()
  await expect(page.getByRole('radio', { name: 'ben 1200' })).toBeChecked()
  await expect(page.getByRole('group', { name: 'Opponent' }).getByRole('radio').first()).toBeChecked() // at the top, no matter how long the list is
  await page.getByRole('searchbox', { name: 'Search friends' }).fill('FRIEND2')
  await expect(page.getByRole('radio', { name: 'ben 1200' })).toHaveCount(0)
  await page.getByRole('searchbox', { name: 'Search friends' }).press('Enter')
  await page.getByRole('button', { name: 'Challenge ben' }).click()
  await expect(page.getByText('Waiting for ben')).toBeVisible()
  const { challenges } = await api(page, 'GET', '/lobby')
  expect(challenges.map((c: { to: number }) => c.to)).toEqual([otherId])
})

test('the trainer judges every move during the game', async ({ page }) => {
  await register(page, 'anna')
  await page.getByRole('link', { name: 'Practice with the trainer' }).click()
  await expect(page.getByRole('heading', { name: 'Practice with the trainer' })).toBeVisible()
  await expect(page.getByRole('switch', { name: 'Rated' })).toBeDisabled()
  await page.getByText('No limit', { exact: true }).click()
  await page.getByRole('group', { name: 'Your color' }).getByText('White').click()
  await page.getByRole('button', { name: 'Start training' }).click()

  const trainer = page.getByRole('region', { name: 'Trainer mode' })
  await expect(trainer).toContainText('Your moves are judged here.')
  await expect(page.getByRole('img', { name: /^Evaluation: / })).toBeVisible()
  const drawn = page.locator('main .cg-shapes :is(circle, line, path)[stroke="#15781B"]')
  await page.getByRole('button', { name: 'Hint' }).click()
  await expect(page.getByRole('button', { name: 'Show the piece' })).toBeVisible()
  await expect(drawn).toHaveCount(0)
  await page.getByRole('button', { name: 'Show the piece' }).click()
  await expect(trainer).toContainText(/Move the piece on [a-h][12]\./)
  await expect(page.locator('main .cg-shapes circle[stroke="#15781B"]')).toHaveCount(1)
  await page.getByRole('button', { name: 'Show the move' }).click()
  await expect(trainer).toContainText(/Play \S+\./)
  await expect(page.locator('main .cg-shapes :is(line, path)[marker-end]')).toHaveCount(1)
  await move(page, 'g2g4', 'white')
  await expect(page.getByRole('button', { name: 'Hint' })).toBeVisible()
  await expect(drawn).toHaveCount(0)
  await expect(trainer).toContainText(/1\. g4.*(Inaccuracy|Mistake|Blunder).* was best/)
  await expect(page.getByRole('region', { name: 'Moves' }).getByRole('listitem').getByRole('button')).toHaveCount(2)
  await expect(page.locator('main [data-mark]')).toHaveCount(1) // on the pawn

  await trainer.getByRole('button', { name: 'What the trainer shows' }).click()
  await page.getByRole('menuitemcheckbox', { name: 'Move ratings' }).click()
  await page.getByRole('menuitemcheckbox', { name: 'Evaluation' }).click()
  await page.keyboard.press('Escape')
  await expect(page.locator('main [data-mark]')).toHaveCount(0)
  await expect(page.getByRole('img', { name: /^Evaluation: / })).toHaveCount(0)
  await expect(trainer).toContainText('was best')
  await page.reload()
  await expect(trainer).toContainText('was best')
  await expect(page.locator('main [data-mark]')).toHaveCount(0)

  await page.getByRole('button', { name: 'Take back' }).click()
  await expect(trainer).toContainText('Your moves are judged here.')
  await expect(page.getByRole('button', { name: 'Take back' })).toBeDisabled()
  await move(page, 'e2e4', 'white')
  await expect(page.getByRole('region', { name: 'Moves' }).getByRole('listitem').getByRole('button')).toHaveCount(2)
  await expect(page.locator('main .cg-shapes [stroke="#003088"]')).toHaveCount(0) // no tip for the next move

  await act(page, 'Resign')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Resign' }).click()
  await expect(page.getByRole('columnheader', { name: 'Blunder' })).toBeVisible({ timeout: 30_000 })
  await expect(trainer).toHaveCount(0)
})

test('the trainer shows threats', async ({ page }) => {
  await register(page, 'anna')
  const { game } = await api(page, 'POST', '/games', { elo: 1400, trainer: true, color: 'white', initial: 0, increment: 0 }) // prettier-ignore
  // Stockfish does not play on demand.
  await page.route(`**/api/games/${game}`, async (route) => {
    const response = await route.fetch()
    await route.fulfill({ response, json: { ...(await response.json()), moves: ['e2e4', 'e7e5', 'a2a3', 'd8h4'] } })
  })
  await page.goto(`/games/${game}`)
  await expect(page.getByRole('region', { name: 'Trainer mode' })).toContainText('Threat: Qxe4+')
  await expect(page.locator('main .cg-shapes line')).toHaveCount(1)
})

test('moves make a sound that can be turned off', async ({ page }) => {
  await page.addInitScript(() => {
    const start = AudioBufferSourceNode.prototype.start
    AudioBufferSourceNode.prototype.start = function (at) {
      const heard = this.buffer?.getChannelData(0).some((sample) => Math.abs(sample) > 0.1)
      const { dataset } = document.documentElement
      if (heard) dataset.sounds = String(Number(dataset.sounds ?? 0) + 1)
      start.call(this, at)
    }
  })
  await register(page, 'anna')
  const { game } = await api(page, 'POST', '/games', { elo: 1400, color: 'white', initial: 0, increment: 0 })
  await page.goto(`/games/${game}`)
  await move(page, 'e2e4', 'white')
  await expect(page.locator('html')).toHaveAttribute('data-sounds', '2') // mine and the answer
  await page.getByRole('button', { name: 'Sounds' }).click()
  await move(page, 'a2a3', 'white')
  await expect(page.getByRole('region', { name: 'Moves' }).getByRole('listitem').getByRole('button')).toHaveCount(4)
  await expect(page.locator('html')).toHaveAttribute('data-sounds', '2')
})

test('premove, promotion and draw offer', async ({ page, browser, baseURL, contextOptions }) => {
  const { other, otherId } = await friends(page, browser, baseURL, contextOptions)
  const game = await startGame(page, other, otherId)
  const both = [page, other]
  const line = ['a2a4', 'b7b5', 'a4b5', 'a7a6', 'b5a6', 'c8b7', 'a6b7', 'h7h6']
  for (const [i, m] of line.entries()) await api(both[i % 2]!, 'POST', `/games/${game}/moves`, { move: m, ply: i })
  await expectLast(page, 'h6')

  // Black moves in advance.
  await expectLast(other, 'h6')
  await move(other, 'g7g6', 'black')
  await move(page, 'b7a8', 'white')
  await page.getByRole('button', { name: 'Knight' }).click()
  await expectLast(page, 'g6')
  await expect(page.getByRole('button', { name: 'bxa8=N' })).toBeVisible()

  await act(page, 'Offer draw')
  await expect(other.getByText('anna offers a draw.')).toBeVisible()
  await other.getByRole('button', { name: 'Accept' }).click()
  await expect(page.getByText('Draw by agreement')).toBeVisible()
})

test('arrows stay in a game without a limit', async ({ page, browser, baseURL, contextOptions }) => {
  const { other, otherId } = await friends(page, browser, baseURL, contextOptions)
  const game = await startGame(page, other, otherId)
  const arrows = page.locator('main .cg-shapes g[cgHash]')

  await page.getByRole('button', { name: 'Plan with arrows' }).click()
  await drag(page, 'g1f3', 'white')
  await expect(arrows).toHaveCount(1)
  await page.getByRole('button', { name: 'Plan with arrows' }).click()
  await drag(page, 'd2d4', 'white', 'right')
  await expect(arrows).toHaveCount(2)
  await expect(arrows.locator('line')).toHaveCount(1)
  await expect(arrows.locator('path')).toHaveAttribute('d', /^M2.5,3.5V1.5H1.6/) // the knight goes up, then left
  await expect(other.locator('main .cg-shapes g[cgHash]')).toHaveCount(0)

  // Arrows are only for legal moves, here also after the planned ones.
  await drag(page, 'a2b4', 'white', 'right')
  await page.getByRole('button', { name: 'Plan with arrows' }).click()
  await drag(page, 'a2b4', 'white')
  await expect(arrows).toHaveCount(2)
  await drag(page, 'f3e5', 'white')
  await expect(arrows).toHaveCount(3)
  await drag(page, 'f3e5', 'white') // again, to remove it
  await page.getByRole('button', { name: 'Plan with arrows' }).click()
  await expect(arrows).toHaveCount(2)
  await page.mouse.move(...(await square(page, 'c1', 'white')))
  await page.mouse.down({ button: 'right' })
  await page.mouse.move(...(await square(page, 'g5', 'white')), { steps: 5 })
  await expect(arrows).toHaveCount(3) // while drawing
  await page.mouse.move(...(await square(page, 'g6', 'white')))
  await expect(arrows).toHaveCount(2)
  await page.mouse.up({ button: 'right' })
  await expect(arrows).toHaveCount(2)

  await page.reload()
  await expect(arrows).toHaveCount(2)
  await api(page, 'POST', `/games/${game}/moves`, { move: 'e2e4', ply: 0 })
  await api(other, 'POST', `/games/${game}/moves`, { move: 'e7e5', ply: 1 })
  await expectLast(page, 'e5')
  await expect(arrows).toHaveCount(2)
  await page.getByRole('button', { name: 'Remove arrows' }).click()
  await expect(arrows).toHaveCount(0)
})

test('a check marks the king and shows where it comes from', async ({ page }) => {
  await register(page, 'anna')
  const { game } = await api(page, 'POST', '/games', { elo: 1400, color: 'white', initial: 0, increment: 0 })
  // A stand-in for the engine, which would not walk into a check on request.
  await page.route(`**/api/games/${game}`, async (route) => {
    const response = await route.fetch()
    const moves = ['e2e4', 'd7d5', 'f1b5']
    await route.fulfill({ response, json: { ...(await response.json()), moves } })
  })
  await page.goto(`/games/${game}`)
  await expect(page.locator('main [data-mark=check]')).toHaveCount(1)
  await expect(page.locator('main .check-line')).toHaveAttribute('d', 'M50 50l300 -300')
  await page.getByRole('button', { name: 'Turn the board' }).click()
  await expect(page.locator('main .check-line')).toHaveAttribute('d', 'M50 50l-300 300')
})

test('everybody picks a board and pieces', async ({ page }) => {
  await register(page, 'anna')
  await page.goto('/settings/appearance')
  await expect(page.getByRole('radio', { name: 'Blue' })).toBeChecked()
  await page.getByText('Walnut', { exact: true }).click()
  await page.getByText('Celtic', { exact: true }).click()
  const { game } = await api(page, 'POST', '/games', { elo: 1400, color: 'white', initial: 0, increment: 0 })
  await page.goto(`/games/${game}`)
  await expect(page.locator('main cg-board')).toHaveCSS('background-color', 'rgb(195, 156, 116)')
  await expect(page.locator('html')).toHaveAttribute('data-pieces', 'celtic')

  // The labels stand out from their squares, whichever way the board is turned.
  const dark = 'rgb(102, 67, 45)'
  const light = 'rgb(195, 156, 116)'
  const label = (text: string) => page.locator('main coord').getByText(text, { exact: true })
  await expect(label('a')).toHaveCSS('color', light)
  await expect(label('1')).toHaveCSS('color', light)
  await expect(label('b')).toHaveCSS('color', dark)
  await expect(label('8')).toHaveCSS('color', dark)
  await page.getByRole('button', { name: 'Turn the board' }).click()
  await expect(label('h')).toHaveCSS('color', light)
  await expect(label('8')).toHaveCSS('color', light)
  await expect(label('a')).toHaveCSS('color', dark)
  await expect(page.locator('main cg-board piece.king.white')).toHaveCSS('background-image', /^url/)
})

test('the whole board fits into the window', async ({ page }) => {
  await register(page, 'anna')
  const { game } = await api(page, 'POST', '/games', { elo: 1400, color: 'white', initial: 0, increment: 0 })
  await page.goto(`/games/${game}`)
  await page.locator('main cg-board').waitFor()
  const board = (await page.locator('main cg-board').boundingBox())!
  const { width, height } = page.viewportSize()!
  expect(board.x).toBeGreaterThanOrEqual(0)
  expect(board.x + board.width).toBeLessThanOrEqual(width)
  expect(board.y + board.height).toBeLessThanOrEqual(height)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(width)
})

test('dragging a piece moves it', async ({ page, browser, baseURL, isMobile }) => {
  test.skip(isMobile, 'uses a mouse')
  const { other, otherId } = await friends(page, browser, baseURL)
  await startGame(page, other, otherId, { initial: 300 })
  await drag(page, 'e2e4', 'white')
  await expectLast(other, 'e4')
  await expect(page.getByRole('timer')).toHaveText(['5:00', '5:00'])
})
