import type { ServiceReady } from '~/types/api';

export function fetchServiceReadiness(): Promise<ServiceReady> {
  return $fetch<ServiceReady>('/health/ready');
}
