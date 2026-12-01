<script setup lang="ts">
const { locales, locale, t } = useI18n();
const localePath = useLocalePath();
const session = useSessionStore();
const hydrated = ref(false);
const mobileMenuOpen = ref(false);
const route = useRoute();
onMounted(() => {
  hydrated.value = true;
  void session.load();
});
const switchLocalePath = useSwitchLocalePath();
const localeHead = useLocaleHead({ seo: true });
const currentLocale = computed(() => locales.value.find((item) => item.code === locale.value));

watch(
  () => route.fullPath,
  () => {
    mobileMenuOpen.value = false;
  },
);

useHead(() => ({
  htmlAttrs: { ...localeHead.value.htmlAttrs, dir: currentLocale.value?.dir || 'ltr' },
  bodyAttrs: { 'data-hydrated': hydrated.value ? 'true' : 'false' },
  link: localeHead.value.link,
  meta: localeHead.value.meta,
}));
</script>

<template>
  <header class="site-header">
    <div class="header-inner">
      <NuxtLink :to="localePath('/')" class="brand-mark" aria-label="AIPath">
        <span class="brand-symbol" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M5 17 11 5l2.3 6H19l-7 8" stroke-linecap="round" stroke-linejoin="round" />
          </svg>
        </span>
        <span>AIPath</span>
      </NuxtLink>
      <nav :aria-label="t('nav.catalog')" class="primary-nav" :class="{ 'is-open': mobileMenuOpen }">
        <NuxtLink :to="localePath('/domains')">{{ t('catalog.domains') }}</NuxtLink>
        <NuxtLink :to="localePath('/learning-paths')">{{ t('catalog.paths') }}</NuxtLink>
        <NuxtLink :to="localePath('/courses')">{{ t('catalog.courses') }}</NuxtLink>
        <NuxtLink :to="localePath('/prompts')">{{ t('catalog.prompts') }}</NuxtLink>
      </nav>
      <div class="header-actions">
        <NuxtLink v-if="session.profile" :to="localePath('/dashboard')" class="account-link">{{
          t('learning.dashboard')
        }}</NuxtLink>
        <NuxtLink v-else :to="localePath('/login')" class="account-link">{{ t('auth.login') }}</NuxtLink>
        <details class="locale-menu" open>
          <summary :aria-label="t('nav.language')">
            <span aria-hidden="true">◎</span>
            <span class="locale-current-label">{{ currentLocale?.name }}</span>
          </summary>
          <ul>
            <li v-for="item in locales" :key="item.code">
              <NuxtLink
                :to="switchLocalePath(item.code)"
                :lang="item.language"
                :dir="item.dir"
                :aria-current="item.code === locale ? 'page' : undefined"
                >{{ item.name }}</NuxtLink
              >
            </li>
          </ul>
        </details>
        <button
          type="button"
          class="mobile-menu-button"
          :aria-expanded="mobileMenuOpen"
          :aria-label="t('nav.catalog')"
          @click="mobileMenuOpen = !mobileMenuOpen"
        >
          <svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M4 7h16M4 12h16M4 17h16" stroke-linecap="round" />
          </svg>
        </button>
      </div>
    </div>
  </header>
  <NuxtPage />
  <footer class="site-footer">
    <div class="footer-inner">
      <span class="brand-mark"><span class="brand-symbol" aria-hidden="true">A</span>AIPath</span>
      <span>{{ t('home.description') }}</span>
    </div>
  </footer>
</template>
