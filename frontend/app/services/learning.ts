import { authWrite } from '~/services/auth';

export function learningRead<T>(path: string, query: Record<string, string | number> = {}): Promise<T> {
  return $fetch<T>(`/api/v1/me/${path}`, { query, retry: 0 });
}

export function learningWrite(path: string, method: 'PUT' | 'DELETE'): Promise<undefined> {
  return authWrite<unknown>(`me/${path}`, method).then(() => undefined);
}
