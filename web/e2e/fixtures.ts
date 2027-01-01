import { spawn } from 'node:child_process'
import { mkdtemp, readdir, rm } from 'node:fs/promises'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Browser, BrowserContextOptions, Page } from '@playwright/test'
import { test as base, expect } from '@playwright/test'

export { expect }

const binary = fileURLToPath(new URL('../../checkmate', import.meta.url))

async function freePort() {
  const server = createServer()
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
  const { port } = server.address() as { port: number }
  await new Promise((resolve) => server.close(resolve))
  return port
}

/** Runs the real binary with an empty database for each test. */
export const test = base.extend({
  // eslint-disable-next-line no-empty-pattern -- Playwright requires the destructuring
  baseURL: async ({}, use) => {
    const dir = await mkdtemp(join(tmpdir(), 'checkmate-'))
    const address = `127.0.0.1:${await freePort()}`
    const server = spawn(binary, {
      env: {
        PATH: process.env.PATH,
        CHECKMATE_STOCKFISH_PATH: process.env.CHECKMATE_STOCKFISH_PATH ?? 'stockfish',
        CHECKMATE_LISTEN_ADDR: address,
        CHECKMATE_DATABASE_PATH: join(dir, 'test.db'),
      },
      stdio: 'inherit',
    })
    const url = `http://${address}`
    await expect.poll(() => fetch(`${url}/api/status`).then((r) => r.ok, () => false)).toBe(true) // prettier-ignore
    await use(url)
    const exited = new Promise((resolve) => server.once('exit', resolve))
    server.kill()
    expect(await exited, 'exit code after SIGTERM').toBe(0)
    expect(await readdir(dir), 'files after a clean shutdown').toEqual(['test.db'])
    await rm(dir, { recursive: true })
  },
})

export const password = 'password1'

export async function register(page: Page, username: string, path = '/register') {
  await page.goto(path)
  await page.getByLabel('Username').fill(username)
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create account' }).click()
  await page.getByRole('button', { name: 'Later' }).click()
  await page.getByRole('button', { name: 'Don’t show again' }).click()
  await expect(page.getByRole('heading', { name: 'Who do you want to play?' })).toBeVisible()
}

/** Opens a second person's browser. */
export async function secondPage(browser: Browser, baseURL: string | undefined, options: BrowserContextOptions = {}) {
  return (await browser.newContext({ baseURL, ...options })).newPage()
}

/** Calls the API as the signed-in user, to set up data that is not under test. */
export async function api(page: Page, method: string, path: string, data?: unknown) {
  const response = await page.request.fetch(`/api${path}`, { method, data })
  expect(response.ok(), `${method} ${path}: ${await response.text()}`).toBe(true)
  return response.json()
}

/** Two people in two browsers who are friends already. The first one is the admin. */
export async function friends(page: Page, browser: Browser, baseURL: string | undefined, options = {}) {
  await register(page, 'anna')
  const { token } = await api(page, 'POST', '/invites')
  const other = await secondPage(browser, baseURL, options)
  await register(other, 'ben', `/register#invite=${token}`)
  await api(other, 'POST', '/friends', { username: 'anna' })
  const { user } = await api(other, 'GET', '/status')
  await api(page, 'POST', `/friends/${user.id}/accept`)
  return { other, otherId: user.id as number }
}

/** Starts a game between the two, with White for the first, and opens it for both. */
export async function startGame(page: Page, other: Page, otherId: number, settings = {}) {
  await api(page, 'POST', '/challenges', { user: otherId, color: 'white', initial: 0, increment: 0, rated: true, ...settings }) // prettier-ignore
  const { challenges } = await api(other, 'GET', '/lobby')
  const { game } = await api(other, 'POST', `/challenges/${challenges[0].id}/accept`)
  await Promise.all([page, other].map((p) => p.goto(`/games/${game}`)))
  return game as number
}

/** The middle of a square such as e4. */
export async function square(page: Page, name: string, side: 'white' | 'black') {
  const box = (await page.locator('main cg-board').boundingBox())!
  const [file, rank] = [name.charCodeAt(0) - 97, Number(name[1]) - 1]
  const [x, y] = side === 'white' ? [file, 7 - rank] : [7 - file, rank]
  return [box.x + ((x + 0.5) * box.width) / 8, box.y + ((y + 0.5) * box.height) / 8] as const
}

/** Taps two squares, with a finger if the device has a touchscreen. */
export async function move(page: Page, uci: string, side: 'white' | 'black') {
  const touch = await page.evaluate(() => navigator.maxTouchPoints > 0)
  for (const name of [uci.slice(0, 2), uci.slice(2, 4)]) {
    const at = await square(page, name, side)
    await (touch ? page.touchscreen.tap(...at) : page.mouse.click(...at))
  }
}

export async function drag(page: Page, uci: string, side: 'white' | 'black', button: 'left' | 'right' = 'left') {
  await page.mouse.move(...(await square(page, uci.slice(0, 2), side)))
  await page.mouse.down({ button })
  await page.mouse.move(...(await square(page, uci.slice(2, 4), side)), { steps: 5 })
  await page.mouse.up({ button })
}

/** Waits until the list of moves ends with this one. */
export async function expectLast(page: Page, san: string) {
  await expect(page.getByRole('region', { name: 'Moves' }).getByRole('listitem').last().getByRole('button').last()).toContainText(san) // prettier-ignore
}

export async function userMenu(page: Page, item: string) {
  await page.getByRole('button', { name: /: User menu$/ }).click()
  await page.getByRole('menuitem', { name: item }).click()
}

/** Uses the sidebar or the bottom bar, whichever is visible. */
export async function navigate(page: Page, name: string) {
  if (name === 'Settings') return userMenu(page, name)
  await page
    .getByRole('link', { name: new RegExp(`^${name}`) })
    .filter({ visible: true })
    .click()
}

export async function openSettings(page: Page, section: string) {
  await navigate(page, 'Settings')
  await page.getByRole('navigation', { name: 'Settings' }).getByRole('link', { name: section }).click()
}

export async function menu(page: Page, name: string, item: string) {
  await page.getByRole('button', { name: `${name}: More actions` }).click()
  await page
    .getByRole('menuitem', { name: item, exact: true })
    .or(page.getByRole('menuitemradio', { name: item }))
    .click()
}

/** Something to do with the whole game: a button next to the board, or in the menu below it. */
export async function act(page: Page, name: string) {
  const more = page.getByRole('button', { name: 'More actions' })
  await expect(page.getByRole('button', { name }).or(more)).toBeVisible()
  if (await more.isVisible()) {
    await more.click()
    await page.getByRole('menuitem', { name }).click()
  } else await page.getByRole('button', { name }).click()
}
