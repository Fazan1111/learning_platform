<script setup lang="ts">
import type { CatalogPage, LessonExample } from '~/types/api';

const { t } = useI18n();
const page = ref(1);
const input = ref('');
const category = ref('');
const { data, pending, error, refresh } = await useCatalogRequest<CatalogPage<LessonExample>>('examples', () => ({
  type: 'prompt',
  page: page.value,
  category: category.value || undefined,
}));
function applyFilter() {
  page.value = 1;
  category.value = input.value.trim();
}
useSeoMeta({ title: () => t('catalog.prompts') });
</script>

<template>
  <main class="page-shell space-y-6">
    <UiPageHeader :title="t('catalog.prompts')" :eyebrow="t('nav.catalog')" />
    <form class="card flex flex-wrap items-end gap-3 p-4 sm:p-5" @submit.prevent="applyFilter">
      <UiAppField :label="t('catalog.category')" class="min-w-56 flex-1">
        <input v-model="input" maxlength="80" class="field-control" />
      </UiAppField>
      <UiAppButton type="submit">{{ t('catalog.filter') }}</UiAppButton>
    </form>
    <CatalogStatus :pending="pending" :failed="!!error" :empty="data?.items.length === 0" @retry="refresh()" />
    <template v-if="data && !error">
      <LessonExample v-for="example in data.items" :key="example.id" :example="example" show-lesson />
      <CatalogPagination :page="page" :has-more="data.hasMore" @change="page = $event" />
    </template>
  </main>
</template>
