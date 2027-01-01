import { expect, password, test } from './fixtures'

test('new users are introduced to the app and can go on later', async ({ page }) => {
  await page.goto('/register?next=/friends')
  await page.getByLabel('Username').fill('anna')
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create account' }).click()

  await expect(page.getByRole('heading', { name: 'What you can do here' })).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Play with friends' })).toBeVisible()
  await page.goto('/welcome/style') // not before the steps in between
  await expect(page).toHaveURL('/welcome/features')
  await page.getByRole('button', { name: 'Next' }).click()
  await expect(page.getByRole('heading', { name: 'Know when it is your turn' })).toBeFocused()

  // Going back does not lose the progress.
  await page.goBack()
  await expect(page.getByRole('heading', { name: 'What you can do here' })).toBeVisible()
  await page.getByRole('button', { name: 'Later' }).click()
  await page.goto('/')
  await page.evaluate(() => localStorage.clear()) // like another device
  await page.reload()
  await page.getByRole('link', { name: 'Continue setup' }).click()
  await expect(page).toHaveURL('/welcome/notifications')

  await page.getByRole('button', { name: 'Skip' }).click()
  await page.getByText('Walnut', { exact: true }).click()
  await expect(page.locator('html')).toHaveAttribute('data-board', 'walnut')
  await page.getByRole('button', { name: 'Done' }).click()
  await expect(page.getByRole('heading', { name: 'Who do you want to play?' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'Continue setup' })).toHaveCount(0)
  await page.goto('/welcome')
  await expect(page).toHaveURL('/')
})

test('the introduction leads on to the page someone came for', async ({ page }) => {
  await page.goto('/register?next=/friends')
  await page.getByLabel('Username').fill('anna')
  await page.getByLabel('Password').fill(password)
  await page.getByRole('button', { name: 'Create account' }).click()
  await page.getByRole('button', { name: 'Later' }).click()
  await expect(page).toHaveURL('/friends')
})
