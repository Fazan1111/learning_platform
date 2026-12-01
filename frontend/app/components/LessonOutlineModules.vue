<script setup lang="ts">
import type { ModuleSummary } from '~/types/api';

defineProps<{ modules: ModuleSummary[]; lessonId: string }>();
const { t } = useI18n();
const localePath = useLocalePath();
</script>

<template>
  <div class="lesson-outline-modules">
    <section v-for="(module, moduleIndex) in modules" :key="module.id" :lang="module.resolvedLocale">
      <h3>{{ t('catalog.module', { number: moduleIndex + 1 }) }} · {{ module.title }}</h3>
      <ol>
        <li v-for="(lesson, lessonIndex) in module.lessons" :key="lesson.id">
          <NuxtLink
            :to="localePath(`/lessons/${lesson.id}`)"
            :class="{ 'is-current': lesson.id === lessonId }"
            :aria-current="lesson.id === lessonId ? 'page' : undefined"
          >
            <span class="lesson-outline-number" aria-hidden="true">{{ lessonIndex + 1 }}</span>
            <span>{{ lesson.title }}</span>
            <small v-if="lesson.id === lessonId">{{ t('catalog.currentLesson') }}</small>
          </NuxtLink>
        </li>
      </ol>
    </section>
  </div>
</template>
