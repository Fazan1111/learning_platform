<script setup lang="ts">
import type { CatalogPage, Course, LearningPath } from '~/types/api';

const props = defineProps<{ domainId: string }>();
const { t } = useI18n();
const pathPage = ref(1);
const coursePage = ref(1);
const [paths, courses] = await Promise.all([
  useCatalogRequest<CatalogPage<LearningPath>>('learning-paths', () => ({
    domainId: props.domainId,
    page: pathPage.value,
  })),
  useCatalogRequest<CatalogPage<Course>>('courses', () => ({
    domainId: props.domainId,
    page: coursePage.value,
  })),
]);
</script>

<template>
  <section class="space-y-3">
    <h2 class="text-xl font-semibold">{{ t('catalog.paths') }}</h2>
    <CatalogStatus
      :pending="paths.pending.value"
      :failed="!!paths.error.value"
      :empty="paths.data.value?.items.length === 0"
      @retry="paths.refresh()"
    />
    <CatalogItems :items="paths.data.value?.items || []" resource="learning-paths" />
    <CatalogPagination :page="pathPage" :has-more="!!paths.data.value?.hasMore" @change="pathPage = $event" />
  </section>
  <section class="space-y-3">
    <h2 class="text-xl font-semibold">{{ t('catalog.courses') }}</h2>
    <CatalogStatus
      :pending="courses.pending.value"
      :failed="!!courses.error.value"
      :empty="courses.data.value?.items.length === 0"
      @retry="courses.refresh()"
    />
    <CatalogItems :items="courses.data.value?.items || []" resource="courses" use-id />
    <CatalogPagination :page="coursePage" :has-more="!!courses.data.value?.hasMore" @change="coursePage = $event" />
  </section>
</template>
