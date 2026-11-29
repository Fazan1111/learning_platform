<script setup lang="ts">
defineProps<{ resolvedLocale: string }>();
const { locale, t } = useI18n();
</script>

<template>
  <p v-if="locale !== resolvedLocale" class="text-sm text-stone-600">{{ t('catalog.fallback') }}</p>
</template>
