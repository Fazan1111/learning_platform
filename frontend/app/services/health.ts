import type { ApiSuccess, ServiceReady } from '~/types/api';

export async function fetchServiceReadiness(): Promise<ServiceReady> {
  const result = await $fetch<ApiSuccess<ServiceReady> | ServiceReady>('/health/ready');
  return 'data' in result ? result.data : result;
}
