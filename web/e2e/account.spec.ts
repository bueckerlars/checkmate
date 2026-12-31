import { api, expect, friends, menu, openSettings, password, register, secondPage, test, userMenu } from './fixtures'

test('nobody registers without an invite until the admin opens registration', async ({
  page,
  browser,
  baseURL,
  isMobile,
}) => {
  await register(page, 'anna')
  const guest = await secondPage(browser, baseURL)
  await guest.goto('/')
  await expect(guest.getByRole('button', { name: 'Log in', exact: true })).toBeVisible()
  await expect(guest.getByRole('link', { name: 'Create account' })).toHaveCount(0)
  if (!isMobile) await expect(guest.getByLabel('Username')).toBeFocused() // a keyboard would cover the page

  await openSettings(page, 'Invite links')
  await page.getByRole('button', { name: 'New invite' }).click()
  const link = await page.getByRole('dialog').getByRole('textbox').inputValue()
  await page.keyboard.press('Escape')
  await register(guest, 'ben', link)

  const late = await secondPage(browser, baseURL)
  await late.goto(link)
  await late.getByLabel('Username').fill('cleo')
  await late.getByLabel('Password').fill(password)
  await late.getByRole('button', { name: 'Create account' }).click()
  await expect(late.getByText('This link is invalid or has expired.')).toBeVisible()

  await openSettings(page, 'Registration')
  await page.getByRole('combobox', { name: 'Registration' }).click()
  await page.getByRole('option', { name: 'Open' }).click()
  await expect(page.getByText('Anyone can register.')).toBeVisible()
  await register(late, 'cleo')
})

test('the admin gives roles, blocks and unblocks', async ({ page, browser, baseURL }) => {
  const { other } = await friends(page, browser, baseURL)
  await openSettings(page, 'Users')
  await expect(page.getByText('Invited by anna')).toBeVisible()
  await menu(page, 'ben', 'Can invite')
  await expect(page.locator('main').getByText('Can invite')).toBeVisible() // not the menu, which closes before it is saved
  await other.reload()
  await openSettings(other, 'Invite links')
  await expect(other.getByRole('button', { name: 'New invite' })).toBeVisible()

  await menu(page, 'ben', 'Block')
  await page.getByRole('alertdialog').getByRole('button', { name: 'Block' }).click()
  await expect(page.getByText('Blocked')).toBeVisible()
  await other.goto('/')
  await other.getByLabel('Username').fill('ben')
  await other.getByLabel('Password').fill(password)
  await other.getByRole('button', { name: 'Log in', exact: true }).click()
  await expect(other.getByText('This account is blocked. Ask the admin.')).toBeVisible()
  await menu(page, 'ben', 'Unblock')
  await expect(page.getByText('Blocked')).toHaveCount(0)
})

test('friends find each other by username', async ({ page, browser, baseURL }) => {
  await register(page, 'anna')
  const { token } = await api(page, 'POST', '/invites')
  const other = await secondPage(browser, baseURL)
  await register(other, 'ben', `/register#invite=${token}`)

  await page.goto('/friends')
  await page.getByLabel('Add friend').fill('nobody')
  await page.getByRole('button', { name: 'Add' }).click()
  await expect(page.getByText('There is nobody with this username.')).toBeVisible()
  await page.getByLabel('Add friend').fill('ben')
  await page.getByRole('button', { name: 'Add' }).click()
  await expect(page.getByText('Request to ben')).toBeVisible()

  await other.goto('/friends')
  await other.getByRole('button', { name: 'Accept' }).click()
  await expect(page.getByRole('link', { name: 'ben' })).toBeVisible()
})

test('logs in with a passkey', async ({ page, baseURL }) => {
  const url = baseURL!.replace('127.0.0.1', 'localhost') // passkeys need a domain
  const client = await page.context().newCDPSession(page)
  await client.send('WebAuthn.enable')
  await client.send('WebAuthn.addVirtualAuthenticator', {
    options: {
      protocol: 'ctap2',
      transport: 'internal',
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  })
  await register(page, 'anna', `${url}/register`)
  await openSettings(page, 'Login and security')
  await page.getByRole('button', { name: 'Add', exact: true }).click()
  await page.getByLabel('Name').fill('phone')
  await page.getByRole('dialog').getByLabel('Current password').fill(password)
  await page.getByRole('dialog').getByRole('button', { name: 'Add' }).click()
  await expect(page.getByText('Passkey added')).toBeVisible()
  await userMenu(page, 'Log out')
  await page.getByRole('button', { name: /passkey/i }).click()
  await expect(page.getByRole('button', { name: 'anna: User menu' })).toBeVisible()
})

test('notifications can be muted, and the app speaks German', async ({ page }) => {
  await register(page, 'anna')
  await openSettings(page, 'Notifications')
  await page.getByRole('switch', { name: 'It is my turn' }).click()
  await expect(page.getByRole('switch', { name: 'It is my turn' })).not.toBeChecked() // is saved
  await page.reload()
  await expect(page.getByRole('switch', { name: 'It is my turn' })).not.toBeChecked()
  await expect(page.getByRole('switch', { name: 'New message in a game' })).toBeChecked()

  await openSettings(page, 'Appearance')
  await page.getByRole('combobox', { name: 'Language' }).click()
  await page.getByRole('option', { name: 'Deutsch' }).click()
  await expect(page.getByRole('combobox', { name: 'Sprache' })).toBeVisible()
})
