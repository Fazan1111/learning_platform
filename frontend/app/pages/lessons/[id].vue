<script setup lang="ts">
import type { LessonDetail } from '~/types/api';

const { t, n } = useI18n();
const route = useRoute();
const localePath = useLocalePath();
const { data, pending, error, refresh } = await useCatalogRequest<LessonDetail>(
  () => `lessons/${encodeURIComponent(String(route.params.id))}`,
);
if (error.value?.statusCode === 404) {
  throw createError({ statusCode: 404, statusMessage: t('catalog.notFound') });
}
useSeoMeta({ title: () => data.value?.title, description: () => data.value?.summary });
</script>

<template>
  <main class="page-shell">
    <CatalogStatus :pending="pending" :failed="!!error" @retry="refresh()" />
    <div v-if="data && !error" class="lesson-layout">
      <article class="card lesson-article space-y-6">
        <NuxtLink :to="localePath(`/courses/${data.courseId}`)" class="font-semibold text-green-800 underline">{{
          t('catalog.course')
        }}</NuxtLink>
        <UiPageHeader :title="data.title" :description="data.summary" />
        <div class="lesson-meta">
          <span>{{ t('catalog.minutes', { count: n(data.estimatedMinutes) }) }}</span>
        </div>
        <CatalogFallback :resolved-locale="data.resolvedLocale" />
        <LessonMarkdown :body="data.body" />
        <section v-if="data.examples.length" class="space-y-4">
          <h2 class="section-title">{{ t('catalog.examples') }}</h2>
          <LessonExample v-for="example in data.examples" :key="example.id" :example="example" />
        </section>
        <LessonActions :lesson-id="data.id" />
        <LessonSignIn />
        <LessonNavigation :course-id="data.courseId" :lesson-id="data.id" />
      </article>
      <aside class="space-y-4 lg:sticky lg:top-28"><ProgressSummary :course-id="data.courseId" /></aside>
    </div>
  </main>
</template>
