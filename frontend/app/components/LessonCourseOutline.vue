<script setup lang="ts">
import type { ModuleSummary } from '~/types/api';

const props = defineProps<{
  modules: ModuleSummary[];
  lessonId: string;
  variant: 'desktop' | 'mobile';
}>();
const { t } = useI18n();

const lessons = computed(() => props.modules.flatMap((module) => module.lessons));
const currentPosition = computed(() => lessons.value.findIndex((lesson) => lesson.id === props.lessonId) + 1);
</script>

<template>
  <details v-if="variant === 'mobile'" class="lesson-outline lesson-outline-mobile">
    <summary class="lesson-outline-mobile-summary">
      <span>
        <strong>{{ t('catalog.courseLessons') }}</strong>
        <small v-if="currentPosition > 0">
          {{ t('catalog.lessonPosition', { current: currentPosition, total: lessons.length }) }}
        </small>
      </span>
      <span class="lesson-outline-chevron" aria-hidden="true" />
    </summary>
    <nav :aria-label="t('catalog.courseLessons')" class="lesson-outline-content">
      <LessonOutlineModules :modules="modules" :lesson-id="lessonId" />
    </nav>
  </details>

  <nav v-else :aria-label="t('catalog.courseLessons')" class="card lesson-outline lesson-outline-desktop">
    <header class="lesson-outline-header">
      <p class="page-eyebrow">{{ t('catalog.courseContents') }}</p>
      <h2>{{ t('catalog.courseLessons') }}</h2>
      <p v-if="currentPosition > 0">
        {{ t('catalog.lessonPosition', { current: currentPosition, total: lessons.length }) }}
      </p>
    </header>
    <div class="lesson-outline-content">
      <LessonOutlineModules :modules="modules" :lesson-id="lessonId" />
    </div>
  </nav>
</template>
