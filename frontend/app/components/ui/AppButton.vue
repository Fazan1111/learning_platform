<script setup lang="ts">
const props = withDefaults(
  defineProps<{
    to?: string;
    href?: string;
    variant?: 'primary' | 'secondary' | 'danger';
    type?: 'button' | 'submit' | 'reset';
    disabled?: boolean;
  }>(),
  { to: undefined, href: undefined, variant: 'primary', type: 'button' },
);

const buttonClass = computed(() => `btn-${props.variant}`);
</script>

<template>
  <NuxtLink v-if="to" :to="to" :class="buttonClass"><slot /></NuxtLink>
  <a v-else-if="href" :href="href" :class="buttonClass"><slot /></a>
  <button v-else :type="type" :class="buttonClass" :disabled="disabled"><slot /></button>
</template>
