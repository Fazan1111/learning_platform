<script setup lang="ts">
import { learningRead } from '~/services/learning';
import type { ProgressSummary } from '~/types/api';

const props = defineProps<{ courseId?: string; pathId?: string }>();
const { t } = useI18n();
const localePath = useLocalePath();
const session = useSessionStore();
const progress = ref<ProgressSummary>();

onMounted(async () => {
  await session.load();
  if (!session.profile) {
    return;
  }
  const query: Record<string, string | number> = props.courseId
    ? { courseId: props.courseId }
    : { pathId: props.pathId || '' };
  try {
    progress.value = await learningRead<ProgressSummary>('progress', query);
  } catch {
    progress.value = undefined;
  }
});
</script>

<template>
  <section v-if="progress" class="card progress-card space-y-2">
    <p>{{ t('learning.progress', { completed: progress.completedCount, total: progress.totalCount }) }}</p>
    <progress :value="progress.completedCount" :max="Math.max(progress.totalCount, 1)" class="w-full" />
    <NuxtLink
      v-if="progress.resumeLessonId"
      :to="localePath(`/lessons/${progress.resumeLessonId}`)"
      class="font-semibold text-green-800 underline"
    >
      {{ t('learning.resume') }}
    </NuxtLink>
  </section>
</template>
