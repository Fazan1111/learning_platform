export async function authWrite<T>(
  path: string,
  method: 'POST' | 'PATCH' | 'PUT' | 'DELETE',
  body: Record<string, string> = {},
): Promise<T> {
  const { csrfToken } = await $fetch<{ csrfToken: string }>('/api/v1/auth/csrf', { retry: 0 });
  return $fetch<T>(`/api/v1/${path}`, {
    method,
    body,
    headers: { 'X-CSRF-Token': csrfToken },
    retry: 0,
  });
}

export function authStatus(error: unknown): number {
  if (typeof error === 'object' && error && 'statusCode' in error) {
    return Number(error.statusCode);
  }
  return 0;
}

export function authCode(error: unknown): string {
  if (typeof error === 'object' && error && 'data' in error) {
    const data = error.data;
    if (typeof data === 'object' && data && 'code' in data && typeof data.code === 'string') {
      return data.code;
    }
  }
  return '';
}
