<script setup lang="ts">
defineProps<{ page: number; hasMore: boolean }>();
defineEmits<{ change: [page: number] }>();
const { t } = useI18n();
</script>

<template>
  <nav
    v-if="page > 1 || hasMore"
    class="mt-8 flex flex-wrap items-center justify-center gap-4"
    :aria-label="t('catalog.page', { page })"
  >
    <button type="button" class="btn-secondary" :disabled="page <= 1" @click="$emit('change', page - 1)">
      {{ t('catalog.previous') }}
    </button>
    <p class="min-w-20 text-center font-semibold">{{ t('catalog.page', { page }) }}</p>
    <button type="button" class="btn-secondary" :disabled="!hasMore" @click="$emit('change', page + 1)">
      {{ t('catalog.next') }}
    </button>
  </nav>
</template>
