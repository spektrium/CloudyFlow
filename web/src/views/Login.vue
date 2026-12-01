<template>
  <main class="relative flex h-full w-full flex-col items-center justify-center">
    <div class="absolute top-4 right-4">
      <ThemeSwitch />
    </div>
    <Error v-if="errorMessage" class="w-full md:w-3xl">
      <span class="whitespace-pre">{{ errorMessage }}</span>
      <span v-if="errorDescription" class="mt-1 whitespace-pre">{{ errorDescription }}</span>
      <a
        v-if="errorUri"
        :href="errorUri"
        target="_blank"
        class="text-wp-link-100 hover:text-wp-link-200 mt-1 cursor-pointer"
      >
        <span>{{ errorUri }}</span>
      </a>
    </Error>

    <div
      class="min-h-sm border-wp-background-400 dark:border-wp-background-100 bg-wp-background-100 dark:bg-wp-background-200 flex w-full flex-col overflow-hidden border md:m-8 md:w-3xl md:flex-row md:rounded-md"
    >
      <div class="bg-wp-primary-200 dark:bg-wp-primary-300 flex min-h-48 items-center justify-center md:w-3/5">
        <svg viewBox="0 0 24 24" class="text-wp-primary-text-100 h-32 w-32 md:h-48 md:w-48" aria-hidden="true">
          <path fill="currentColor" d="M12 2 22 12 12 22 2 12Z" />
        </svg>
      </div>
      <div class="flex min-h-48 flex-col items-center justify-center gap-4 p-4 text-center md:w-2/5">
        <form v-if="bootstrap" class="flex w-full flex-col gap-2 text-left" @submit.prevent="createAdmin">
          <h1 class="text-wp-text-100 text-xl">{{ $t('login_bootstrap_title') }}</h1>
          <TextField v-model="setupSecret" type="password" autocomplete="off" :placeholder="$t('login_bootstrap_secret')" />
          <TextField v-model="setupLogin" :placeholder="$t('username')" />
          <TextField v-model="setupEmail" :placeholder="$t('email')" />
          <TextField v-model="setupPassword" type="password" autocomplete="new-password" :placeholder="$t('password')" />
          <Button type="submit" :disabled="pending" :text="$t('login_bootstrap_submit')" />
        </form>
        <form class="flex w-full flex-col gap-2 text-left" @submit.prevent="signIn">
          <h1 class="text-wp-text-100 text-xl">{{ $t('login_local_title') }}</h1>
          <TextField v-model="identifier" :placeholder="$t('login_identifier')" />
          <TextField v-model="localPassword" type="password" autocomplete="current-password" :placeholder="$t('password')" />
          <Button type="submit" :disabled="pending" :text="$t('login')" />
        </form>
        <h2 v-if="forgesWithNameAndFavicon.length > 0" class="text-wp-text-100 text-xl">{{ $t('login_to_woodpecker_with') }}</h2>
        <div class="flex flex-col gap-2">
          <Button
            v-for="forge in forgesWithNameAndFavicon"
            :key="forge.id"
            :start-icon="forge.type === 'addon' ? 'repo' : forge.type"
            class="whitespace-normal!"
            @click="authenticate(forge.id)"
          >
            <div class="mr-2 w-4">
              <img
                v-if="forge.favicon && !failedForgeFavicons.has(forge.id)"
                :src="forge.favicon"
                :alt="$t('login_to_woodpecker_with', { forge: forge.name })"
                @error="() => failedForgeFavicons.add(forge.id)"
              />
              <Icon v-else :name="forge.type === 'addon' ? 'repo' : forge.type" />
            </div>

            {{ forge.name }}
          </Button>
        </div>
      </div>
    </div>
  </main>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import Button from '~/components/atomic/Button.vue';
import ThemeSwitch from '~/components/layout/shell/ThemeSwitch.vue';
import Error from '~/components/atomic/Error.vue';
import Icon from '~/components/atomic/Icon.vue';
import TextField from '~/components/form/TextField.vue';
import useApiClient from '~/compositions/useApiClient';
import useAuthentication from '~/compositions/useAuthentication';
import { useWPTitle } from '~/compositions/useWPTitle';
import { forgeDisplayName } from '~/lib/forgeDisplayName';
import type { Forge } from '~/lib/api/types';
import { httpUrl } from '~/lib/utils';

const route = useRoute();
const { authenticate } = useAuthentication();
const i18n = useI18n();
const apiClient = useApiClient();

const forges = ref<Forge[]>([]);
const bootstrap = ref(false);
const pending = ref(false);
const setupSecret = ref('');
const setupLogin = ref('');
const setupEmail = ref('');
const setupPassword = ref('');
const identifier = ref('');
const localPassword = ref('');

const authErrorMessages = {
  oauth_error: i18n.t('oauth_error'),
  internal_error: i18n.t('internal_error'),
  registration_closed: i18n.t('registration_closed'),
  access_denied: i18n.t('access_denied'),
  invalid_state: i18n.t('invalid_state'),
  org_access_denied: i18n.t('org_access_denied'),
};

const errorMessage = ref<string>();
const errorDescription = ref<string>(route.query.error_description as string);
const errorUri = computed(() => httpUrl(route.query.error_uri as string | undefined));

onMounted(async () => {
  try {
    bootstrap.value = (await apiClient.getSetup()).bootstrap;
  } catch {
    bootstrap.value = false;
  }
  forges.value = (await apiClient.getForges()) ?? [];

  if (route.query.error) {
    const error = route.query.error as keyof typeof authErrorMessages;
    errorMessage.value = authErrorMessages[error] ?? error;
  }
});

useWPTitle(computed(() => [i18n.t('login')]));

async function createAdmin() {
  pending.value = true;
  errorMessage.value = undefined;
  try {
    await apiClient.createAdmin({
      token: setupSecret.value,
      login: setupLogin.value,
      email: setupEmail.value,
      password: setupPassword.value,
    });
    window.location.href = '/';
  } catch (caught) {
    errorMessage.value = caught instanceof globalThis.Error ? caught.message : i18n.t('login_local_failed');
  } finally {
    pending.value = false;
  }
}

async function signIn() {
  pending.value = true;
  errorMessage.value = undefined;
  try {
    await apiClient.loginLocal({ login: identifier.value, password: localPassword.value });
    window.location.href = '/';
  } catch (caught) {
    errorMessage.value = caught instanceof globalThis.Error ? caught.message : i18n.t('login_local_failed');
  } finally {
    pending.value = false;
  }
}

const failedForgeFavicons = ref(new Set<number>()); // Track which favicons failed to load

const forgesWithNameAndFavicon = computed(() =>
  forges.value.map((forge) => {
    let favicon: null | string = null;

    if ((forge.url !== undefined && forge.url !== '') || (forge.oauth_host !== undefined && forge.oauth_host !== '')) {
      const url = new URL(forge.oauth_host ?? forge.url);
      favicon = `${url.origin}/favicon.ico`;
    }

    return {
      ...forge,
      name: forgeDisplayName(forge),
      favicon,
    };
  }),
);
</script>
