<script setup lang="ts">
import type { CatalogItem, CatalogPage } from '~/types/api';

const { t } = useI18n();
const page = ref(1);
const { data, pending, error, refresh } = await useCatalogRequest<CatalogPage<CatalogItem>>('domains', () => ({
  page: page.value,
}));
useSeoMeta({ title: () => t('catalog.domains') });
</script>

<template>
  <main class="page-shell">
    <UiPageHeader :title="t('catalog.domains')" :eyebrow="t('nav.catalog')" />
    <CatalogStatus :pending="pending" :failed="!!error" :empty="data?.items.length === 0" @retry="refresh()" />
    <template v-if="data && !error">
      <CatalogItems :items="data.items" resource="domains" />
      <CatalogPagination :page="page" :has-more="data.hasMore" @change="page = $event" />
    </template>
  </main>
</template>
