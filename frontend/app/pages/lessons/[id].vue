<script setup lang="ts">
import type { Course, LessonDetail, ModuleSummary } from '~/types/api';

const { t, n } = useI18n();
const route = useRoute();
const localePath = useLocalePath();
const { data, pending, error, refresh } = await useCatalogRequest<LessonDetail>(
  () => `lessons/${encodeURIComponent(String(route.params.id))}`,
);
if (error.value?.statusCode === 404) {
  throw createError({ statusCode: 404, statusMessage: t('catalog.notFound') });
}
const courseRequest = data.value
  ? await useCatalogRequest<Course & { modules: ModuleSummary[] }>(`courses/${encodeURIComponent(data.value.courseId)}`)
  : null;
const modules = computed(() => courseRequest?.data.value?.modules ?? []);
useSeoMeta({ title: () => data.value?.title, description: () => data.value?.summary });
</script>

<template>
  <main class="page-shell">
    <CatalogStatus :pending="pending" :failed="!!error" @retry="refresh()" />
    <div v-if="data && !error" class="lesson-layout">
      <article :lang="data.resolvedLocale" class="card lesson-article">
        <header class="lesson-hero">
          <NuxtLink :to="localePath(`/courses/${data.courseId}`)" class="lesson-breadcrumb">
            <span aria-hidden="true">←</span>
            <span>{{ t('catalog.course') }}</span>
          </NuxtLink>
          <UiPageHeader class="lesson-page-header" :title="data.title" :description="data.summary" />
          <div class="lesson-meta">
            <span>{{ t('catalog.minutes', { count: n(data.estimatedMinutes) }) }}</span>
          </div>
        </header>
        <div class="lesson-body space-y-8">
          <LessonCourseOutline v-if="modules.length" :modules="modules" :lesson-id="data.id" variant="mobile" />
          <CatalogFallback :resolved-locale="data.resolvedLocale" />
          <LessonMarkdown :body="data.body" />
          <section v-if="data.examples.length" class="lesson-examples space-y-4">
            <h2 class="section-title">{{ t('catalog.examples') }}</h2>
            <LessonExample v-for="example in data.examples" :key="example.id" :example="example" />
          </section>
          <LessonActions :lesson-id="data.id" />
          <LessonSignIn />
          <LessonNavigation v-if="modules.length" :modules="modules" :lesson-id="data.id" />
        </div>
      </article>
      <aside class="lesson-sidebar space-y-4">
        <LessonCourseOutline v-if="modules.length" :modules="modules" :lesson-id="data.id" variant="desktop" />
        <ProgressSummary :course-id="data.courseId" />
      </aside>
    </div>
  </main>
</template>
