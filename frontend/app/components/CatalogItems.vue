<script setup lang="ts">
import type { CatalogItem } from '~/types/api';

defineProps<{ items: CatalogItem[]; resource: string; useId?: boolean }>();
const localePath = useLocalePath();
</script>

<template>
  <ul v-if="items.length" class="catalog-grid">
    <li v-for="item in items" :key="item.id" class="card catalog-card">
      <NuxtLink :to="localePath(`/${resource}/${useId ? item.id : item.slug}`)">
        {{ item.title }}
      </NuxtLink>
      <p class="mt-3 leading-relaxed">{{ item.summary }}</p>
      <CatalogFallback :resolved-locale="item.resolvedLocale" />
    </li>
  </ul>
</template>
