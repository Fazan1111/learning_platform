<script setup lang="ts">
import type { LessonExample } from '~/types/api';

const props = defineProps<{ example: LessonExample; showLesson?: boolean }>();
const { t } = useI18n();
const localePath = useLocalePath();
const copyState = ref<'copied' | 'copyError' | undefined>();

async function copy() {
  try {
    await navigator.clipboard.writeText(props.example.body);
    copyState.value = 'copied';
  } catch {
    copyState.value = 'copyError';
  }
}
</script>

<template>
  <article class="card space-y-3 p-5">
    <h3 class="text-lg font-bold">{{ example.title }}</h3>
    <CatalogFallback :resolved-locale="example.resolvedLocale" />
    <a
      v-if="example.type === 'external_link' && isSafeCatalogLink(example.body)"
      :href="example.body"
      class="break-all underline"
      rel="noreferrer"
      dir="ltr"
      >{{ example.body }}</a
    >
    <pre
      v-else-if="['code', 'sql', 'command'].includes(example.type)"
      dir="ltr"
      class="example-code"
    ><code>{{ example.body }}</code></pre>
    <p v-else class="whitespace-pre-wrap break-words">{{ example.body }}</p>
    <button type="button" class="btn-secondary" @click="copy">{{ t('catalog.copy') }}</button>
    <span v-if="copyState" role="status">{{ t(`catalog.${copyState}`) }}</span>
    <NuxtLink v-if="showLesson" :to="localePath(`/lessons/${example.lessonId}`)" class="block underline">
      {{ t('catalog.readLesson') }}
    </NuxtLink>
  </article>
</template>
