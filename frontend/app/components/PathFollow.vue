<script setup lang="ts">
import { learningRead, learningWrite } from '~/services/learning';
import type { CatalogPage, FollowedPath } from '~/types/api';

const props = defineProps<{ pathId: string }>();
const { t, locale } = useI18n();
const session = useSessionStore();
const followed = ref(false);
const pending = ref(false);

onMounted(async () => {
  await session.load();
  if (!session.profile) {
    return;
  }
  try {
    const paths = await learningRead<CatalogPage<FollowedPath>>('learning-paths', { locale: locale.value, limit: 100 });
    followed.value = paths.items.some((path) => path.id === props.pathId);
  } catch {
    followed.value = false;
  }
});

async function toggle() {
  if (pending.value) {
    return;
  }
  pending.value = true;
  try {
    await learningWrite(`learning-paths/${props.pathId}`, followed.value ? 'DELETE' : 'PUT');
    followed.value = !followed.value;
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <button v-if="session.profile" type="button" class="btn-secondary" :disabled="pending" @click="toggle">
    {{ followed ? t('learning.unfollow') : t('learning.follow') }}
  </button>
</template>
