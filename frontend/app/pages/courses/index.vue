<script setup lang="ts">
import type { CatalogPage, Course } from '~/types/api';

const { t } = useI18n();
const route = useRoute();
const level = ref('');
const page = ref(1);
const { data, pending, error, refresh } = await useCatalogRequest<CatalogPage<Course>>('courses', () => ({
  domainId: typeof route.query.domainId === 'string' ? route.query.domainId : undefined,
  pathId: typeof route.query.pathId === 'string' ? route.query.pathId : undefined,
  level: level.value || undefined,
  page: page.value,
}));
useSeoMeta({ title: () => t('catalog.courses') });
</script>

<template>
  <main class="page-shell space-y-6">
    <UiPageHeader :title="t('catalog.courses')" :eyebrow="t('nav.catalog')" />
    <UiAppField :label="t('catalog.level')" class="max-w-xs">
      <select v-model="level" class="field-control" @change="page = 1">
        <option value="">{{ t('catalog.allLevels') }}</option>
        <option v-for="item in ['beginner', 'intermediate', 'advanced']" :key="item" :value="item">
          {{ t(`catalog.${item}`) }}
        </option>
      </select>
    </UiAppField>
    <CatalogStatus :pending="pending" :failed="!!error" :empty="data?.items.length === 0" @retry="refresh()" />
    <template v-if="data && !error">
      <CatalogItems :items="data.items" resource="courses" use-id />
      <CatalogPagination :page="page" :has-more="data.hasMore" @change="page = $event" />
    </template>
  </main>
</template>
