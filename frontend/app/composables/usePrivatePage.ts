export function usePrivatePage() {
  if (import.meta.server) {
    useResponseHeader('Cache-Control').value = 'no-store';
    useResponseHeader('Referrer-Policy').value = 'no-referrer';
  }
  useSeoMeta({ robots: 'noindex, nofollow' });
}
