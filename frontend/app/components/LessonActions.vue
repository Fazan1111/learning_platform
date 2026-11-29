<script setup lang="ts">
import { learningRead, learningWrite } from '~/services/learning';
import type { LessonState } from '~/types/api';

const props = defineProps<{ lessonId: string }>();
const { t } = useI18n();
const session = useSessionStore();
const state = ref<LessonState>();
const pending = ref(false);
const failed = ref(false);

onMounted(async () => {
  await session.load();
  if (!session.profile) {
    return;
  }
  try {
    await learningWrite(`progress/${props.lessonId}/opened`, 'PUT');
    state.value = await learningRead<LessonState>(`progress/${props.lessonId}`);
  } catch {
    failed.value = true;
  }
});

async function complete() {
  if (pending.value || state.value?.completedAt) {
    return;
  }
  pending.value = true;
  failed.value = false;
  try {
    await learningWrite(`progress/${props.lessonId}/completed`, 'PUT');
    state.value = await learningRead<LessonState>(`progress/${props.lessonId}`);
  } catch {
    failed.value = true;
  } finally {
    pending.value = false;
  }
}

async function toggleBookmark() {
  if (pending.value || !state.value) {
    return;
  }
  pending.value = true;
  failed.value = false;
  try {
    const method = state.value.bookmarked ? 'DELETE' : 'PUT';
    await learningWrite(`bookmarks/${props.lessonId}`, method);
    state.value.bookmarked = !state.value.bookmarked;
  } catch {
    failed.value = true;
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <section v-if="session.profile" class="flex flex-wrap items-center gap-3 border-t border-stone-200 pt-6">
    <button type="button" class="btn-primary" :disabled="pending || !!state?.completedAt" @click="complete">
      {{ state?.completedAt ? t('learning.completed') : t('learning.markComplete') }}
    </button>
    <button type="button" class="btn-secondary" :disabled="pending || !state" @click="toggleBookmark">
      {{ state?.bookmarked ? t('learning.removeBookmark') : t('learning.bookmark') }}
    </button>
    <p v-if="failed" role="alert">{{ t('learning.error') }}</p>
  </section>
</template>
