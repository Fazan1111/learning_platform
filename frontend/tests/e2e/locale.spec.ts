import { expect, test } from '@playwright/test';

for (const locale of ['en', 'km', 'ms', 'ar']) {
  test(`renders ${locale} with the expected direction`, async ({ page }) => {
    const response = await page.goto(`/${locale}`);
    expect(response?.ok()).toBe(true);
    await expect(page.locator('html')).toHaveAttribute('lang', locale);
    await expect(page.locator('html')).toHaveAttribute('dir', locale === 'ar' ? 'rtl' : 'ltr');
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();
    await expect(page.getByRole('link', { name: 'English' })).toHaveAttribute('href', '/en');
  });
}

test('redirects an English browser from the root', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/en\/?$/);
});

test('switches to Arabic with the keyboard at a narrow viewport', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 700 });
  await page.goto('/en');
  const arabic = page.getByRole('link', { name: 'العربية' });
  await arabic.focus();
  await page.keyboard.press('Enter');
  await expect(page).toHaveURL(/\/ar\/?$/);
  await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
  await expect(page.getByRole('link', { name: 'العربية' })).toHaveAttribute('aria-current', 'page');
});
