<script setup lang="ts">
import type { Course, ModuleSummary } from '~/types/api';

const { t } = useI18n();
const route = useRoute();
const { data, pending, error, refresh } = await useCatalogRequest<Course & { modules: ModuleSummary[] }>(
  () => `courses/${encodeURIComponent(String(route.params.id))}`,
);
if (error.value?.statusCode === 404) {
  throw createError({ statusCode: 404, statusMessage: t('catalog.notFound') });
}
useSeoMeta({ title: () => data.value?.title, description: () => data.value?.summary });
</script>

<template>
  <main class="page-shell space-y-8">
    <CatalogStatus :pending="pending" :failed="!!error" @retry="refresh()" />
    <template v-if="data && !error">
      <UiPageHeader :title="data.title" :description="data.summary" :eyebrow="t('catalog.courses')" />
      <CatalogFallback :resolved-locale="data.resolvedLocale" />
      <ProgressSummary :course-id="data.id" />
      <UiAppCard v-for="module in data.modules" :key="module.id" as="section" class="space-y-4">
        <h2 class="section-title">{{ module.title }}</h2>
        <p class="text-stone-600">{{ module.summary }}</p>
        <CatalogFallback :resolved-locale="module.resolvedLocale" />
        <CatalogItems :items="module.lessons" resource="lessons" use-id />
      </UiAppCard>
      <p v-if="!data.modules.length">{{ t('catalog.empty') }}</p>
    </template>
  </main>
</template>
