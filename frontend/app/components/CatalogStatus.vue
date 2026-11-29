<script setup lang="ts">
defineProps<{ pending: boolean; failed: boolean; empty?: boolean }>();
defineEmits<{ retry: [] }>();
const { t } = useI18n();
</script>

<template>
  <p v-if="pending" class="status-panel" role="status">{{ t('catalog.loading') }}</p>
  <div v-else-if="failed" class="status-panel" role="alert">
    <p>{{ t('catalog.error') }}</p>
    <button class="btn-secondary mt-3" type="button" @click="$emit('retry')">
      {{ t('catalog.retry') }}
    </button>
  </div>
  <p v-else-if="empty" class="status-panel">{{ t('catalog.empty') }}</p>
</template>
