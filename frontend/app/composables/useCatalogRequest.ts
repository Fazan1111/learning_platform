import type { MaybeRefOrGetter } from 'vue';

export function useCatalogRequest<T>(
  path: MaybeRefOrGetter<string>,
  filters: MaybeRefOrGetter<Record<string, string | number | undefined>> = {},
) {
  const { locale } = useI18n();
  if (import.meta.server) {
    useResponseHeader('Cache-Control').value = 'no-store';
  }

  return useFetch<T>(() => `/api/v1/${toValue(path)}`, {
    query: computed(() => ({ ...toValue(filters), locale: locale.value })),
    credentials: 'omit',
    retry: 0,
  });
}
