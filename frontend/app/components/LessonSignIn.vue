<script setup lang="ts">
const { t } = useI18n();
const route = useRoute();
const localePath = useLocalePath();
const session = useSessionStore();
</script>

<template>
  <NuxtLink
    v-if="session.loaded && !session.profile"
    :to="localePath({ path: '/login', query: { returnTo: route.fullPath } })"
    class="btn-primary"
  >
    {{ t('auth.lessonGate') }}
  </NuxtLink>
</template>
