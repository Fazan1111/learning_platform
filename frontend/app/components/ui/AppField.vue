<script setup lang="ts">
defineProps<{ label: string; hint?: string }>();
</script>

<template>
  <label class="field-label">
    <span>{{ label }}</span>
    <slot />
    <span v-if="hint" class="text-sm font-normal text-stone-500">{{ hint }}</span>
  </label>
</template>
