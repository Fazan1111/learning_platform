import { expect, test } from '@playwright/test';

const lessonId = '77813273-91e1-4a50-bf53-773fdf470007';
const courseId = '77813273-91e1-4a50-bf53-773fdf470005';
const titles = {
  en: 'A test lesson',
  km: 'មេរៀនសាកល្បង',
  ms: 'Pelajaran ujian',
  ar: 'درس اختباري',
};

for (const [locale, title] of Object.entries(titles)) {
  test(`serves the public lesson in ${locale} without a session`, async ({ page }) => {
    const response = await page.goto(`/${locale}/lessons/${lessonId}`);
    expect(response?.status()).toBe(200);
    expect(response?.headers()['cache-control']).toBe('no-store');
    await expect(page.getByRole('heading', { level: 1, name: title })).toBeVisible();
    await expect(page.locator('article img')).toHaveCount(0);
    await expect(page.locator('article a[href^="javascript:"]')).toHaveCount(0);
  });
}

test('a guest can open a backend course and its lesson without signing in', async ({ page }) => {
  const response = await page.goto(`/en/courses/${courseId}`);
  expect(response?.status()).toBe(200);
  await expect(page.getByRole('heading', { level: 1, name: 'Public course' })).toBeVisible();

  await page.getByRole('link', { name: titles.en }).click();
  await expect(page).toHaveURL(`/en/lessons/${lessonId}`);
  await expect(page.getByRole('heading', { level: 1, name: titles.en })).toBeVisible();
  await expect(page.getByRole('heading', { level: 1, name: 'Sign in' })).toHaveCount(0);
});

test('copies a public lesson prompt', async ({ context, page }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto(`/en/lessons/${lessonId}`);
  await expect(page.locator('body')).toHaveAttribute('data-hydrated', 'true');
  await page.getByRole('button', { name: 'Copy', exact: true }).click();
  await expect(page.getByRole('status')).toHaveText('Copied');
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('Text to copy');
});
