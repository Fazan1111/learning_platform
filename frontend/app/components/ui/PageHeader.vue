<script setup lang="ts">
defineProps<{ title: string; eyebrow?: string; description?: string }>();
</script>

<template>
  <header class="mb-8 space-y-3 sm:mb-10">
    <p v-if="eyebrow" class="page-eyebrow">{{ eyebrow }}</p>
    <h1 class="page-title">{{ title }}</h1>
    <p v-if="description" class="lead">{{ description }}</p>
    <div v-if="$slots.actions" class="flex flex-wrap gap-3 pt-2"><slot name="actions" /></div>
  </header>
</template>
