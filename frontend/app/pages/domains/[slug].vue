<script setup lang="ts">
import type { CatalogItem } from '~/types/api';

const { t } = useI18n();
const route = useRoute();
const localePath = useLocalePath();
const slug = computed(() => encodeURIComponent(String(route.params.slug)));
const { data, pending, error, refresh } = await useCatalogRequest<CatalogItem>(() => `domains/${slug.value}`);
if (error.value?.statusCode === 404) {
  throw createError({ statusCode: 404, statusMessage: t('catalog.notFound') });
}

useSeoMeta({ title: () => data.value?.title, description: () => data.value?.summary });
</script>

<template>
  <main class="page-shell space-y-8">
    <NuxtLink :to="localePath('/domains')" class="font-semibold text-green-800 underline">{{
      t('catalog.domains')
    }}</NuxtLink>
    <CatalogStatus :pending="pending" :failed="!!error" @retry="refresh()" />
    <template v-if="data && !error">
      <UiPageHeader :title="data.title" :description="data.summary" :eyebrow="t('catalog.domains')" />
      <CatalogFallback :resolved-locale="data.resolvedLocale" />
      <DomainCollections :key="data.id" :domain-id="data.id" />
    </template>
  </main>
</template>
