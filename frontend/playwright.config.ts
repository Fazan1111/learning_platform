import { defineConfig } from '@playwright/test';

const webPort = Number(process.env.PLAYWRIGHT_WEB_PORT || '3000');
const fixturePort = Number(process.env.PLAYWRIGHT_FIXTURE_PORT || '18080');

export default defineConfig({
  testDir: './tests/e2e',
  use: {
    baseURL: `http://127.0.0.1:${webPort}`,
    permissions: ['clipboard-read', 'clipboard-write'],
  },
  webServer: [
    {
      command: 'node tests/e2e/catalog-fixture.mjs',
      url: `http://127.0.0.1:${fixturePort}/health/live`,
      env: { PLAYWRIGHT_FIXTURE_PORT: String(fixturePort) },
    },
    {
      command: `pnpm dev --host 127.0.0.1 --port ${webPort}`,
      url: `http://127.0.0.1:${webPort}/en`,
      env: {
        NUXT_IGNORE_LOCK: '1',
        NUXT_CATALOG_API_ORIGIN: `http://127.0.0.1:${fixturePort}`,
        NUXT_AUTH_API_ORIGIN: `http://127.0.0.1:${fixturePort}`,
      },
    },
  ],
});
