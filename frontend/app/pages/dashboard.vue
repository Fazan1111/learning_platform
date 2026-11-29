<script setup lang="ts">
import { learningRead } from '~/services/learning';
import type { Bookmark, CatalogPage, FollowedPath } from '~/types/api';

const { t, locale } = useI18n();
const localePath = useLocalePath();
const session = useSessionStore();
const paths = ref<FollowedPath[]>([]);
const bookmarks = ref<Bookmark[]>([]);
const pending = ref(true);
const failed = ref(false);
usePrivatePage();
useSeoMeta({ title: () => t('learning.dashboard') });

onMounted(async () => {
  await session.load();
  if (!session.profile) {
    await navigateTo(localePath({ path: '/login', query: { returnTo: localePath('/dashboard') } }));
    return;
  }
  try {
    const [followed, saved] = await Promise.all([
      learningRead<CatalogPage<FollowedPath>>('learning-paths', { locale: locale.value, limit: 20 }),
      learningRead<CatalogPage<Bookmark>>('bookmarks', { locale: locale.value, limit: 20 }),
    ]);
    paths.value = followed.items;
    bookmarks.value = saved.items;
  } catch {
    failed.value = true;
  } finally {
    pending.value = false;
  }
});
</script>

<template>
  <main class="page-shell space-y-10">
    <UiPageHeader :title="t('learning.dashboard')" :eyebrow="session.profile?.displayName" />
    <p v-if="pending" role="status">{{ t('catalog.loading') }}</p>
    <p v-else-if="failed" role="alert">{{ t('learning.error') }}</p>
    <template v-else>
      <section class="space-y-4">
        <h2 class="section-title">{{ t('learning.followedPaths') }}</h2>
        <p v-if="!paths.length">{{ t('learning.noFollowedPaths') }}</p>
        <article v-for="path in paths" :key="path.id" class="card space-y-3 p-5">
          <NuxtLink :to="localePath(`/learning-paths/${path.slug}`)" class="font-semibold underline">
            {{ path.title }}
          </NuxtLink>
          <p>{{ path.summary }}</p>
          <ProgressSummary :path-id="path.id" />
        </article>
      </section>
      <section class="space-y-4">
        <h2 class="section-title">{{ t('learning.bookmarks') }}</h2>
        <p v-if="!bookmarks.length">{{ t('learning.noBookmarks') }}</p>
        <article v-for="bookmark in bookmarks" :key="bookmark.lessonId" class="card p-5">
          <NuxtLink :to="localePath(`/lessons/${bookmark.lessonId}`)" class="font-semibold underline">
            {{ bookmark.title }}
          </NuxtLink>
          <p>{{ bookmark.summary }}</p>
        </article>
      </section>
    </template>
  </main>
</template>
