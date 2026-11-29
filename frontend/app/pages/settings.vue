<script setup lang="ts">
import { authStatus, authWrite } from '~/services/auth';
import { getFirebaseGoogleIDToken } from '~/services/firebaseAuth';
import type { Profile } from '~/types/auth';

const { t, locale, locales } = useI18n();
const localePath = useLocalePath();
const switchLocalePath = useSwitchLocalePath();
const session = useSessionStore();
usePrivatePage();
useSeoMeta({ title: () => t('auth.settings') });

const displayName = ref('');
const preferredLocale = ref(locale.value);
const password = ref('');
const confirmed = ref(false);
const proved = ref(false);
const message = ref('');
const pending = ref(false);

onMounted(async () => {
  await session.load();
  if (!session.profile) {
    await navigateTo(localePath({ path: '/login', query: { returnTo: localePath('/settings') } }));
    return;
  }
  displayName.value = session.profile.displayName;
  preferredLocale.value = session.profile.locale;
});

async function run(action: () => Promise<void>) {
  if (pending.value) {
    return;
  }
  pending.value = true;
  message.value = '';
  try {
    await action();
  } catch (failure) {
    message.value = authStatus(failure) === 429 ? 'limited' : 'requestFailed';
  } finally {
    pending.value = false;
  }
}

function save() {
  return run(async () => {
    const profile = await authWrite<Profile>('me', 'PATCH', {
      displayName: displayName.value,
      locale: preferredLocale.value,
    });
    session.setProfile(profile);
    message.value = 'saved';
    if (locale.value !== profile.locale) {
      await navigateTo(switchLocalePath(profile.locale));
    }
  });
}

function reauthenticate() {
  return run(async () => {
    await authWrite('auth/reauth', 'POST', { password: password.value });
    proved.value = true;
    password.value = '';
    message.value = 'reauthenticated';
  });
}

function firebaseGoogle(intent: 'link' | 'reauth') {
  return run(async () => {
    const idToken = await getFirebaseGoogleIDToken();
    await authWrite('auth/firebase', 'POST', { idToken, intent, locale: locale.value });
    if (intent === 'reauth') {
      proved.value = true;
      message.value = 'reauthenticated';
    } else {
      message.value = 'linked';
    }
  });
}

function logout() {
  return run(async () => {
    await authWrite('auth/logout', 'POST');
    session.setProfile(null);
    await navigateTo(localePath('/'));
  });
}

function deleteAccount() {
  if (!proved.value || !confirmed.value) {
    return;
  }
  return run(async () => {
    await authWrite('me', 'DELETE');
    session.setProfile(null);
    await navigateTo(localePath('/'));
  });
}
</script>

<template>
  <main class="page-narrow space-y-6">
    <UiPageHeader :title="t('auth.settings')" :eyebrow="session.profile?.email" />
    <p v-if="!session.loaded" role="status">{{ t('auth.working') }}</p>
    <template v-else-if="session.profile">
      <form class="card space-y-4 p-5 sm:p-6" @submit.prevent="save">
        <UiAppField :label="t('auth.displayName')">
          <input v-model="displayName" required maxlength="100" class="field-control" />
        </UiAppField>
        <UiAppField :label="t('nav.language')">
          <select v-model="preferredLocale" class="field-control">
            <option v-for="item in locales" :key="item.code" :value="item.code">{{ item.name }}</option>
          </select>
        </UiAppField>
        <UiAppButton type="submit" :disabled="pending">{{ t('auth.save') }}</UiAppButton>
      </form>

      <section class="card space-y-4 p-5 sm:p-6">
        <h2 class="section-title">{{ t('auth.sensitive') }}</h2>
        <form v-if="!proved" class="space-y-3" @submit.prevent="reauthenticate">
          <UiAppField :label="t('auth.password')">
            <input v-model="password" type="password" autocomplete="current-password" required class="field-control" />
          </UiAppField>
          <UiAppButton type="submit" :disabled="pending">{{ t('auth.reauth') }}</UiAppButton>
          <button type="button" class="block underline" :disabled="pending" @click="firebaseGoogle('reauth')">
            {{ t('auth.googleReauth') }}
          </button>
        </form>
        <template v-else>
          <button type="button" class="block underline" :disabled="pending" @click="firebaseGoogle('link')">
            {{ t('auth.googleLink') }}
          </button>
          <label class="flex items-center gap-2">
            <input v-model="confirmed" type="checkbox" />
            {{ t('auth.confirmDelete') }}
          </label>
          <button type="button" class="btn-danger" :disabled="pending || !confirmed" @click="deleteAccount">
            {{ t('auth.delete') }}
          </button>
        </template>
      </section>
      <p v-if="message" class="status-panel" role="status">{{ t(`auth.${message}`) }}</p>
      <button type="button" class="btn-secondary" :disabled="pending" @click="logout">
        {{ t('auth.logout') }}
      </button>
    </template>
  </main>
</template>
