<script setup lang="ts">
const { t } = useI18n();
const localePath = useLocalePath();

useSeoMeta({ title: () => t('home.title'), description: () => t('home.description') });
</script>

<template>
  <main class="page-shell py-0">
    <section class="hero">
      <div class="hero-copy">
        <p class="page-eyebrow">AIPath · {{ t('catalog.paths') }}</p>
        <h1 class="hero-title">{{ t('home.title') }}</h1>
        <p class="lead">{{ t('home.description') }}</p>
        <div class="hero-actions">
          <UiAppButton :to="localePath('/learning-paths')">{{ t('catalog.paths') }}</UiAppButton>
          <UiAppButton :to="localePath('/courses')" variant="secondary">{{ t('catalog.courses') }}</UiAppButton>
        </div>
      </div>
      <div class="hero-visual" aria-hidden="true">
        <div class="hero-orbit" />
        <div class="hero-card-main">
          <span class="mini-label">{{ t('learning.dashboard') }}</span>
          <h2>{{ t('home.title') }}</h2>
          <p class="text-stone-500">{{ t('home.description') }}</p>
          <div class="progress-track"><span /></div>
          <small>{{ t('learning.progress', { completed: 7, total: 10 }) }}</small>
        </div>
        <div class="floating-chip one"><span class="chip-icon">✦</span>{{ t('catalog.prompts') }}</div>
        <div class="floating-chip two"><span class="chip-icon">✓</span>{{ t('learning.completed') }}</div>
      </div>
    </section>
    <section class="home-categories" :aria-label="t('nav.catalog')">
      <NuxtLink :to="localePath('/domains')" class="card home-category">
        <strong>{{ t('catalog.domains') }}</strong><span>{{ t('home.description') }}</span>
      </NuxtLink>
      <NuxtLink :to="localePath('/learning-paths')" class="card home-category">
        <strong>{{ t('catalog.paths') }}</strong><span>{{ t('home.description') }}</span>
      </NuxtLink>
      <NuxtLink :to="localePath('/courses')" class="card home-category">
        <strong>{{ t('catalog.courses') }}</strong><span>{{ t('home.description') }}</span>
      </NuxtLink>
    </section>
  </main>
</template>
