<script setup lang="ts">
import type { CatalogPage, LearningPath } from '~/types/api';

const { t } = useI18n();
const page = ref(1);
const { data, pending, error, refresh } = await useCatalogRequest<CatalogPage<LearningPath>>('learning-paths', () => ({
  page: page.value,
}));
useSeoMeta({ title: () => t('catalog.paths') });
</script>

<template>
  <main class="page-shell space-y-6">
    <UiPageHeader :title="t('catalog.paths')" :eyebrow="t('nav.catalog')" />
    <CatalogStatus :pending="pending" :failed="!!error" :empty="data?.items.length === 0" @retry="refresh()" />
    <template v-if="data && !error">
      <CatalogItems :items="data.items" resource="learning-paths" />
      <CatalogPagination :page="page" :has-more="data.hasMore" @change="page = $event" />
    </template>
  </main>
</template>
