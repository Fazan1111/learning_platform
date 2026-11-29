<script setup lang="ts">
import type { Course, LearningPath } from '~/types/api';

const { t } = useI18n();
const route = useRoute();
const { data, pending, error, refresh } = await useCatalogRequest<LearningPath & { courses: Course[] }>(
  () => `learning-paths/${encodeURIComponent(String(route.params.slug))}`,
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
      <UiPageHeader :title="data.title" :description="data.summary" :eyebrow="t('catalog.paths')" />
      <CatalogFallback :resolved-locale="data.resolvedLocale" />
      <div class="flex flex-wrap gap-3">
        <PathFollow :path-id="data.id" />
      </div>
      <ProgressSummary :path-id="data.id" />
      <h2 class="section-title">{{ t('catalog.courses') }}</h2>
      <p v-if="!data.courses.length">{{ t('catalog.empty') }}</p>
      <CatalogItems :items="data.courses" resource="courses" use-id />
    </template>
  </main>
</template>
