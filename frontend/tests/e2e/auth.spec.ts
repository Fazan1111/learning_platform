import { expect, test, type Page } from '@playwright/test';

const lessonId = '77813273-91e1-4a50-bf53-773fdf470007';
const lessonPath = `/en/lessons/${lessonId}`;
const email = 'learner@example.test';
const password = 'fixture-only-passphrase';

async function signIn(page: Page) {
  await expect(page.locator('body')).toHaveAttribute('data-hydrated', 'true');
  await page.getByLabel('Email', { exact: true }).fill(email);
  await page.getByLabel('Password', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Sign in', exact: true }).click();
}

test('a guest can sign in and return to the lesson', async ({ page }) => {
  await page.goto(lessonPath);
  const gate = page.getByRole('link', { name: 'Sign in to save your progress' });
  await expect(gate).toBeVisible();
  await gate.click();
  await expect(page).toHaveURL((url) => {
    return url.pathname === '/en/login' && url.searchParams.get('returnTo') === lessonPath;
  });

  await signIn(page);

  await expect(page).toHaveURL((url) => url.pathname === lessonPath);
  await expect(page.getByRole('heading', { level: 1, name: 'A test lesson' })).toBeVisible();
  const complete = page.getByRole('button', { name: 'Mark complete' });
  await expect(complete).toBeEnabled();
  await complete.click();
  await expect(page.getByRole('button', { name: 'Completed' })).toBeDisabled();
  await page.getByRole('button', { name: 'Bookmark', exact: true }).click();
  await expect(page.getByRole('button', { name: 'Remove bookmark' })).toBeVisible();

  const response = await page.goto('/en/settings');
  expect(response?.headers()['cache-control']).toContain('no-store');
  await expect(page.getByRole('heading', { name: 'Account settings' })).toBeVisible();
});

test('sign-in discards a return destination on a different origin', async ({ page }) => {
  const returnTo = 'https://unexpected.example.test/account';
  await page.goto(`/en/login?${new URLSearchParams({ returnTo })}`);
  const originalOrigin = new URL(page.url()).origin;

  await signIn(page);

  await expect(page).toHaveURL((url) => {
    return url.origin === originalOrigin && /^\/en(?:\/|$)/.test(url.pathname) && url.pathname !== '/en/login';
  });
});
