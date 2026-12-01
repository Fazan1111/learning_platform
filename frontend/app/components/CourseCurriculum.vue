<script setup lang="ts">
import type { ModuleSummary } from '~/types/api';

const props = defineProps<{ modules: ModuleSummary[] }>();
const { t } = useI18n();
const localePath = useLocalePath();

const lessonCount = computed(() => props.modules.reduce((total, module) => total + module.lessons.length, 0));
</script>

<template>
  <section class="course-curriculum" aria-labelledby="course-curriculum-title">
    <header class="course-curriculum-header">
      <div>
        <p class="page-eyebrow">{{ t('catalog.courseContents') }}</p>
        <h2 id="course-curriculum-title" class="section-title">{{ t('catalog.curriculum') }}</h2>
      </div>
      <span class="course-curriculum-count">{{ t('catalog.lessonCount', lessonCount) }}</span>
    </header>

    <ol v-if="modules.length" class="course-module-list">
      <li v-for="(module, moduleIndex) in modules" :key="module.id">
        <article :lang="module.resolvedLocale" class="course-module-card">
          <header class="course-module-header">
            <div class="course-module-heading">
              <span class="course-module-number" aria-hidden="true">
                {{ String(moduleIndex + 1).padStart(2, '0') }}
              </span>
              <div>
                <p class="course-module-label">{{ t('catalog.module', { number: moduleIndex + 1 }) }}</p>
                <h3>{{ module.title }}</h3>
              </div>
            </div>
            <span class="course-module-count">
              {{ t('catalog.lessonCount', module.lessons.length) }}
            </span>
          </header>

          <p v-if="module.summary" class="course-module-summary">{{ module.summary }}</p>
          <CatalogFallback :resolved-locale="module.resolvedLocale" />

          <ol v-if="module.lessons.length" class="course-lesson-list">
            <li v-for="(lesson, lessonIndex) in module.lessons" :key="lesson.id">
              <NuxtLink :to="localePath(`/lessons/${lesson.id}`)" class="course-lesson-row">
                <span class="course-lesson-number" aria-hidden="true">{{ lessonIndex + 1 }}</span>
                <div class="course-lesson-content">
                  <strong>{{ lesson.title }}</strong>
                  <span v-if="lesson.summary">{{ lesson.summary }}</span>
                  <CatalogFallback :resolved-locale="lesson.resolvedLocale" />
                </div>
                <span class="course-lesson-meta">
                  {{ t('catalog.minutes', { count: lesson.estimatedMinutes }) }}
                </span>
                <span class="course-lesson-arrow" aria-hidden="true" />
              </NuxtLink>
            </li>
          </ol>
          <p v-else class="course-module-empty">{{ t('catalog.empty') }}</p>
        </article>
      </li>
    </ol>
    <p v-else class="course-module-empty">{{ t('catalog.empty') }}</p>
  </section>
</template>
