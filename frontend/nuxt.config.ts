import tailwindcss from '@tailwindcss/vite';

const devApiOrigin = process.env.NUXT_DEV_API_ORIGIN || 'http://localhost:8080';

export default defineNuxtConfig({
  modules: ['@nuxtjs/i18n', '@nuxt/eslint', '@pinia/nuxt'],
  css: ['~/assets/main.css'],
  vite: { plugins: [tailwindcss()] },
  typescript: { strict: true },
  runtimeConfig: {
    catalogApiOrigin: devApiOrigin,
    authApiOrigin: process.env.NUXT_AUTH_API_ORIGIN || process.env.NUXT_CATALOG_API_ORIGIN || devApiOrigin,
    public: {
      firebase: {
        apiKey: '',
        authDomain: '',
        projectId: '',
        appId: '',
      },
    },
  },
  i18n: {
    strategy: 'prefix',
    baseUrl: process.env.NUXT_PUBLIC_SITE_URL || '',
    defaultLocale: 'en',
    detectBrowserLanguage: {
      useCookie: true,
      cookieKey: 'aipath_locale',
      fallbackLocale: 'en',
      redirectOn: 'root',
    },
    locales: [
      { code: 'en', language: 'en', name: 'English', dir: 'ltr', file: 'en.json' },
      { code: 'km', language: 'km', name: 'ខ្មែរ', dir: 'ltr', file: 'km.json' },
      { code: 'ms', language: 'ms', name: 'Bahasa Melayu', dir: 'ltr', file: 'ms.json' },
      { code: 'ar', language: 'ar', name: 'العربية', dir: 'rtl', file: 'ar.json' },
    ],
  },
  eslint: { config: { stylistic: false } },
  routeRules: {
    '/**': {
      headers: {
        'X-Content-Type-Options': 'nosniff',
        'Referrer-Policy': 'strict-origin-when-cross-origin',
        'Content-Security-Policy': "frame-ancestors 'none'",
      },
    },
    '/': { headers: { 'Cache-Control': 'private, no-store' } },
    '/health/**': { headers: { 'Cache-Control': 'no-store' } },
  },
  nitro: {
    devProxy: {
      '/health': { target: new URL('/health', devApiOrigin).href },
    },
  },
});
