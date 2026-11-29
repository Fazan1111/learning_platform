<script setup lang="ts">
import type { Course, ModuleSummary } from '~/types/api';

const props = defineProps<{ courseId: string; lessonId: string }>();
const { t } = useI18n();
const localePath = useLocalePath();
const { data } = await useCatalogRequest<Course & { modules: ModuleSummary[] }>(
  () => `courses/${encodeURIComponent(props.courseId)}`,
);
const lessons = computed(() => data.value?.modules.flatMap((module) => module.lessons) || []);
const position = computed(() => lessons.value.findIndex((lesson) => lesson.id === props.lessonId));
const previous = computed(() => lessons.value[position.value - 1]);
const next = computed(() => (position.value >= 0 ? lessons.value[position.value + 1] : undefined));
</script>

<template>
  <nav v-if="previous || next" :aria-label="t('catalog.navigation')" class="flex flex-wrap gap-4 border-t pt-5">
    <NuxtLink v-if="previous" :to="localePath(`/lessons/${previous.id}`)" class="underline" rel="prev">
      {{ t('catalog.previous') }} · {{ previous.title }}
    </NuxtLink>
    <NuxtLink v-if="next" :to="localePath(`/lessons/${next.id}`)" class="underline" rel="next">
      {{ t('catalog.next') }} · {{ next.title }}
    </NuxtLink>
  </nav>
</template>
