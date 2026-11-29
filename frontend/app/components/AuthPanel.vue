<script setup lang="ts">
import { authCode, authStatus, authWrite } from '~/services/auth';
import { getFirebaseGoogleIDToken } from '~/services/firebaseAuth';
import type { AuthMode, Profile } from '~/types/auth';

const props = defineProps<{ mode: AuthMode }>();
const { locale, t } = useI18n();
const route = useRoute();
const localePath = useLocalePath();
const session = useSessionStore();
usePrivatePage();

const email = ref('');
const password = ref('');
const displayName = ref('');
const token = ref('');
const pending = ref(false);
const error = ref('');
const completed = ref(false);
const resetMode = computed(() => props.mode === 'reset-password');
const verifyMode = computed(() => props.mode === 'verify-email');
const tokenMode = computed(() => resetMode.value || verifyMode.value);
const returnTo = computed(() => safeAuthReturn(route.query.returnTo, locale.value));
const title = computed(() => t(`auth.${props.mode}`));
useSeoMeta({ title });

onMounted(() => {
  if (tokenMode.value) {
    const value = new URLSearchParams(window.location.hash.slice(1)).get('token') || '';
    token.value = value.length <= 256 ? value : '';
  }
});

function getBody(): Record<string, string> {
  switch (props.mode) {
    case 'register':
      return { email: email.value, password: password.value, displayName: displayName.value, locale: locale.value };
    case 'forgot-password':
      return { email: email.value };
    case 'verify-email':
    case 'reset-password':
      return { token: token.value, password: password.value };
    default:
      return { email: email.value, password: password.value };
  }
}

async function submit() {
  if (pending.value) {
    return;
  }
  pending.value = true;
  error.value = '';
  try {
    if (props.mode === 'login') {
      session.setProfile(await authWrite<Profile>('auth/login', 'POST', getBody()));
      await navigateTo(returnTo.value);
    } else {
      await authWrite(`auth/${props.mode}`, 'POST', getBody());
      completed.value = true;
      password.value = '';
    }
  } catch (failure) {
    const code = authCode(failure);
    error.value =
      authStatus(failure) === 429
        ? 'limited'
        : code === 'EMAIL_VERIFICATION_REQUIRED'
          ? 'unverified'
          : props.mode === 'login' && authStatus(failure) === 401
            ? 'invalidLogin'
            : 'requestFailed';
  } finally {
    pending.value = false;
  }
}

async function resend() {
  if (pending.value || !email.value) {
    return;
  }
  pending.value = true;
  error.value = '';
  try {
    await authWrite('auth/resend-verification', 'POST', { email: email.value });
    completed.value = true;
  } catch (failure) {
    error.value = authStatus(failure) === 429 ? 'limited' : 'requestFailed';
  } finally {
    pending.value = false;
  }
}

async function googleSignIn() {
  if (pending.value) {
    return;
  }
  pending.value = true;
  error.value = '';
  try {
    const idToken = await getFirebaseGoogleIDToken();
    session.setProfile(
      await authWrite<Profile>('auth/firebase', 'POST', {
        idToken,
        intent: 'signin',
        locale: locale.value,
      }),
    );
    await navigateTo(returnTo.value);
  } catch {
    error.value = 'googleFailed';
  } finally {
    pending.value = false;
  }
}
</script>

<template>
  <main class="page-shell py-0">
    <div class="auth-wrap">
      <aside class="auth-aside">
        <p class="page-eyebrow">AIPath</p>
        <h2 class="mt-3 text-4xl font-extrabold tracking-tight">{{ t('home.title') }}</h2>
        <p class="lead mt-4">{{ t('home.description') }}</p>
      </aside>
      <section class="card auth-card">
        <h1 class="section-title mb-2">{{ title }}</h1>
        <template v-if="completed">
          <p class="status-panel mt-5" role="status">
            {{ t(tokenMode ? (verifyMode ? 'auth.verified' : 'auth.resetDone') : 'auth.checkEmail') }}
          </p>
          <UiAppButton :to="localePath({ path: '/login', query: { returnTo } })" class="mt-5">
            {{ t('auth.login') }}
          </UiAppButton>
        </template>
        <template v-else>
          <p v-if="verifyMode" class="mt-3 text-stone-600">{{ t('auth.verifyHelp') }}</p>
          <p v-if="tokenMode && !token" class="mt-3 text-sm text-stone-500">{{ t('auth.tokenHelp') }}</p>
          <form class="mt-6 space-y-4" @submit.prevent="submit">
            <UiAppField v-if="mode === 'register'" :label="t('auth.displayName')">
              <input v-model="displayName" autocomplete="name" required maxlength="100" class="field-control" />
            </UiAppField>
            <UiAppField v-if="!tokenMode" :label="t('auth.email')">
              <input v-model="email" type="email" autocomplete="email" required maxlength="254" class="field-control" />
            </UiAppField>
            <UiAppField v-if="mode !== 'forgot-password'" :label="t('auth.password')">
              <input
                v-model="password"
                type="password"
                :autocomplete="mode === 'register' || resetMode ? 'new-password' : 'current-password'"
                required
                maxlength="256"
                class="field-control"
              />
            </UiAppField>
            <p v-if="error" class="status-panel text-red-800" role="alert">{{ t(`auth.${error}`) }}</p>
            <UiAppButton type="submit" :disabled="pending || (tokenMode && !token)" class="w-full">
              {{ pending ? t('auth.working') : title }}
            </UiAppButton>
          </form>
          <div v-if="mode === 'login'" class="mt-5 grid gap-3 text-center">
            <UiAppButton variant="secondary" :disabled="pending" @click="googleSignIn">{{
              t('auth.google')
            }}</UiAppButton>
            <div class="flex flex-wrap justify-center gap-x-4 gap-y-2 text-sm">
              <NuxtLink
                :to="localePath({ path: '/register', query: { returnTo } })"
                class="font-semibold text-green-800 underline"
                >{{ t('auth.register') }}</NuxtLink
              >
              <NuxtLink :to="localePath('/forgot-password')" class="font-semibold text-green-800 underline">{{
                t('auth.forgot-password')
              }}</NuxtLink>
              <button
                type="button"
                class="font-semibold text-green-800 underline disabled:opacity-50"
                :disabled="pending || !email"
                @click="resend"
              >
                {{ t('auth.resend') }}
              </button>
            </div>
          </div>
        </template>
      </section>
    </div>
  </main>
</template>
