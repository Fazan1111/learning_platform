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

test('uses Khmer lesson typography without compressed heading spacing', async ({ page }) => {
  await page.goto(`/km/lessons/${lessonId}`);

  const article = page.locator('article.lesson-article');
  await expect(article).toHaveAttribute('lang', 'km');
  await expect(article).toHaveCSS('font-family', /Noto Sans Khmer.*Battambang.*Khmer OS Battambang.*Khmer Sangam MN/);
  await expect(page.getByRole('heading', { level: 1, name: titles.km })).toHaveCSS('letter-spacing', 'normal');
});

test('renders lesson hierarchy, paragraphs, and lists for scanning', async ({ page }) => {
  await page.goto(`/en/lessons/${lessonId}`);

  await expect(page.getByRole('heading', { level: 2, name: 'Fixture heading' })).toBeVisible();
  await expect(page.getByRole('heading', { level: 3, name: 'Useful details' })).toBeVisible();
  await expect(page.getByText('A paragraph wrapped across two source lines.')).toBeVisible();
  await expect(page.locator('.prose-content ul > li')).toHaveCount(2);
  await expect(page.locator('.prose-content ol > li')).toHaveCount(2);
});

test('shows every course lesson in the desktop lesson sidebar', async ({ page }) => {
  await page.goto(`/en/lessons/${lessonId}`);

  const outline = page.locator('.lesson-outline-desktop');
  await expect(outline.getByRole('heading', { level: 2, name: 'Course lessons' })).toBeVisible();
  await expect(outline.locator('.lesson-outline-modules section')).toHaveCount(2);
  await expect(outline.getByRole('link')).toHaveCount(2);
  await expect(outline.getByRole('link', { name: /A test lesson/ })).toHaveAttribute('aria-current', 'page');
});

test('places reading content to the right for non-Arabic lessons and mirrors Arabic', async ({ page }) => {
  await page.goto(`/en/lessons/${lessonId}`);
  const englishArticle = await page.locator('.lesson-article').boundingBox();
  const englishSidebar = await page.locator('.lesson-sidebar').boundingBox();
  expect(englishArticle?.x).toBeGreaterThan(englishSidebar?.x || 0);

  await page.goto(`/ar/lessons/${lessonId}`);
  await expect(page.locator('html')).toHaveAttribute('dir', 'rtl');
  const arabicArticle = await page.locator('.lesson-article').boundingBox();
  const arabicSidebar = await page.locator('.lesson-sidebar').boundingBox();
  expect(arabicArticle?.x).toBeLessThan(arabicSidebar?.x || 0);
});

test('uses an expandable course outline on mobile lessons', async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 720 });
  await page.goto(`/en/lessons/${lessonId}`);

  const outline = page.locator('.lesson-outline-mobile');
  await expect(outline.getByText('Lesson 1 of 2')).toBeVisible();
  await outline.locator('summary').click();
  await expect(outline).toHaveAttribute('open', '');
  await expect(outline.getByRole('link')).toHaveCount(2);
  await expect(outline.getByRole('link', { name: /A test lesson/ })).toHaveAttribute('aria-current', 'page');
});

test('a guest can open a backend course and its lesson without signing in', async ({ page }) => {
  const response = await page.goto(`/en/courses/${courseId}`);
  expect(response?.status()).toBe(200);
  await expect(page.getByRole('heading', { level: 1, name: 'Public course' })).toBeVisible();

  await page.getByRole('link', { name: titles.en }).click();
  await expect(page).toHaveURL(`/en/lessons/${lessonId}`);
  await expect(page.getByRole('heading', { level: 1, name: titles.en })).toBeVisible();
  await expect(page.getByRole('heading', { level: 1, name: 'Sign in' })).toHaveCount(0);
});

test('groups course lessons under their ordered modules', async ({ page }) => {
  await page.goto(`/en/courses/${courseId}`);

  const modules = page.locator('.course-module-card');
  await expect(modules).toHaveCount(2);
  await expect(modules.nth(0).getByRole('heading', { level: 3, name: 'Start here' })).toBeVisible();
  await expect(modules.nth(0).locator('.course-lesson-row')).toHaveCount(1);
  await expect(modules.nth(1).getByRole('heading', { level: 3, name: 'Build confidence' })).toBeVisible();
  await expect(modules.nth(1).getByRole('link', { name: /Practice lesson/ })).toBeVisible();
  await expect(page.getByText('2 lessons', { exact: true })).toBeVisible();
});

test('copies a public lesson prompt', async ({ context, page }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write']);
  await page.goto(`/en/lessons/${lessonId}`);
  await expect(page.locator('body')).toHaveAttribute('data-hydrated', 'true');
  await page.getByRole('button', { name: 'Copy', exact: true }).click();
  await expect(page.getByRole('status')).toHaveText('Copied');
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('Text to copy');
});
