import { authStatus, authWrite } from '~/services/auth';
import type { Profile } from '~/types/auth';

export const useSessionStore = defineStore('session', () => {
  const profile = ref<Profile | null>(null);
  const loaded = ref(false);
  let inFlight: Promise<void> | undefined;
  let revision = 0;

  function setProfile(value: Profile | null) {
    revision++;
    profile.value = value;
    loaded.value = true;
  }

  async function fetchProfile(): Promise<Profile | null> {
    try {
      return await $fetch<Profile>('/api/v1/me', { retry: 0 });
    } catch (error) {
      if (authStatus(error) !== 401) {
        return null;
      }
      try {
        return await authWrite<Profile>('auth/refresh', 'POST');
      } catch {
        return null;
      }
    }
  }

  function load(): Promise<void> {
    if (loaded.value || !import.meta.client) {
      return Promise.resolve();
    }
    const startedAt = revision;
    if (!inFlight) {
      inFlight = fetchProfile()
        .then((value) => {
          if (startedAt === revision) {
            setProfile(value);
          }
        })
        .finally(() => {
          inFlight = undefined;
        });
    }
    return inFlight;
  }

  return { profile, loaded, load, setProfile };
});
