<template>
  <Settings :title="$t('user.settings.general.general')">
    <InputField :label="$t('user.settings.general.language')">
      <template #default="{ id }">
        <SelectField :id="id" v-model="selectedLocale" class="mt-2" :options="localeOptions" />
      </template>
      <template #description>
        <i18n-t keypath="help_translating" tag="p">
          <a
            rel="noopener noreferrer"
            href="https://translate.woodpecker-ci.org/projects/woodpecker-ci/ui/"
            target="_blank"
            class="underline"
          >
            {{ $t('weblate') }}
          </a>
        </i18n-t>
      </template>
    </InputField>

    <InputField v-slot="{ id }" :label="$t('user.settings.general.theme.theme')">
      <SelectField
        :id="id"
        v-model="storeTheme"
        :options="[
          { value: 'auto', text: $t('user.settings.general.theme.auto') },
          { value: 'light', text: $t('user.settings.general.theme.light') },
          { value: 'dark', text: $t('user.settings.general.theme.dark') },
        ]"
      />
    </InputField>

    <InputField :label="$t('password')">
      <form class="mt-2 flex flex-col gap-2" @submit.prevent="savePassword">
        <TextField v-model="currentPassword" type="password" autocomplete="current-password" :placeholder="$t('password_current')" />
        <TextField v-model="nextPassword" type="password" autocomplete="new-password" :placeholder="$t('password_new')" />
        <Button type="submit" :disabled="passwordPending" :text="$t('password_save')" />
        <p v-if="passwordMessage" class="text-wp-text-alt-100">{{ passwordMessage }}</p>
      </form>
    </InputField>

    <InputField :label="$t('user.settings.general.pipeline_logs.pipeline_logs')">
      <Checkbox
        v-model="collapseLogGroupsByDefault"
        :label="$t('user.settings.general.pipeline_logs.collapse_groups.collapse')"
        :description="$t('user.settings.general.pipeline_logs.collapse_groups.desc')"
      />
    </InputField>
  </Settings>
</template>

<script lang="ts" setup>
import { useStorage } from '@vueuse/core';
import { SUPPORTED_LOCALES } from 'virtual:vue-i18n-supported-locales';
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import Button from '~/components/atomic/Button.vue';
import Checkbox from '~/components/form/Checkbox.vue';
import InputField from '~/components/form/InputField.vue';
import SelectField from '~/components/form/SelectField.vue';
import TextField from '~/components/form/TextField.vue';
import Settings from '~/components/layout/Settings.vue';
import useApiClient from '~/compositions/useApiClient';
import { setI18nLanguage } from '~/compositions/useI18n';
import { useTheme } from '~/compositions/useTheme';
import useUserConfig from '~/compositions/useUserConfig';
import { useWPTitle } from '~/compositions/useWPTitle';

const { locale, t } = useI18n();
const apiClient = useApiClient();
const currentPassword = ref('');
const nextPassword = ref('');
const passwordPending = ref(false);
const passwordMessage = ref('');

async function savePassword() {
  passwordPending.value = true;
  passwordMessage.value = '';
  try {
    await apiClient.changePassword({ current: currentPassword.value, next: nextPassword.value });
    currentPassword.value = '';
    nextPassword.value = '';
    passwordMessage.value = t('password_save');
  } catch (error) {
    passwordMessage.value = error instanceof Error ? error.message : t('unknown_error');
  } finally {
    passwordPending.value = false;
  }
}
const { storeTheme } = useTheme();
const { userConfig, setUserConfig } = useUserConfig();

const collapseLogGroupsByDefault = computed<boolean>({
  get() {
    return userConfig.value.collapseLogGroupsByDefault;
  },
  set(value) {
    setUserConfig('collapseLogGroupsByDefault', value);
  },
});

const localeOptions = computed(() =>
  SUPPORTED_LOCALES.map((supportedLocale) => ({
    value: supportedLocale,
    text: new Intl.DisplayNames(supportedLocale, { type: 'language' }).of(supportedLocale) || supportedLocale,
  })),
);

const storedLocale = useStorage('woodpecker:locale', locale.value);
const selectedLocale = computed<string>({
  async set(_selectedLocale) {
    await setI18nLanguage(_selectedLocale);
    storedLocale.value = _selectedLocale;
  },
  get() {
    return storedLocale.value;
  },
});

useWPTitle(computed(() => [t('user.settings.general.general'), t('user.settings.settings')]));
</script>
