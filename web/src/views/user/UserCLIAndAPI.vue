<template>
  <Settings :title="$t('user.settings.cli_and_api.cli_and_api')" :description="$t('user.settings.cli_and_api.desc')">
    <InputField :label="$t('user.settings.cli_and_api.cli_usage')">
      <template #headerActions>
        <a :href="cliDownload" target="_blank" class="text-wp-link-100 hover:text-wp-link-200 ml-4">{{
          $t('user.settings.cli_and_api.download_cli')
        }}</a>
      </template>
      <pre class="code-box">{{ usageWithCli }}</pre>
    </InputField>

    <InputField :label="$t('user.settings.cli_and_api.token')">
      <template #titleActions>
        <Button class="ml-auto" :text="$t('user.settings.cli_and_api.reset_token')" @click="resetToken" />
      </template>
      <pre class="code-box">{{ token }}</pre>
    </InputField>

    <InputField :label="$t('personal_token')">
      <form class="mb-2 flex flex-col gap-2" @submit.prevent="createPersonalToken">
        <TextField v-model="tokenName" :placeholder="$t('personal_token_name')" />
        <Button type="submit" :disabled="tokenPending" :text="$t('personal_token_create')" />
      </form>
      <p v-if="createdToken" class="text-wp-text-100 mb-2 break-all">
        {{ $t('personal_token_once') }}
        <span class="code-box mt-1 block">{{ createdToken }}</span>
      </p>
      <ul class="flex flex-col gap-1">
        <li v-for="item in personalTokens" :key="item.id" class="flex items-center justify-between gap-2">
          <span>{{ item.name }}</span>
          <Button v-if="!item.revoked" :text="$t('personal_token_revoke')" @click="revokePersonalToken(item.id)" />
        </li>
      </ul>
    </InputField>

    <InputField :label="$t('user.settings.cli_and_api.api_usage')">
      <template #headerActions>
        <a
          v-if="enableSwagger"
          :href="`${address}/swagger/index.html`"
          target="_blank"
          class="text-wp-link-100 hover:text-wp-link-200 ml-4"
        >
          {{ $t('user.settings.cli_and_api.swagger_ui') }}
        </a>
      </template>
      <pre class="code-box">{{ usageWithCurl }}</pre>
    </InputField>
  </Settings>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import Button from '~/components/atomic/Button.vue';
import InputField from '~/components/form/InputField.vue';
import TextField from '~/components/form/TextField.vue';
import Settings from '~/components/layout/Settings.vue';
import useApiClient from '~/compositions/useApiClient';
import useConfig from '~/compositions/useConfig';
import { useWPTitle } from '~/compositions/useWPTitle';

const { rootPath, enableSwagger } = useConfig();

const apiClient = useApiClient();
const token = ref<string | undefined>();
const tokenName = ref('');
const createdToken = ref('');
const tokenPending = ref(false);
const personalTokens = ref<{ id: number; name: string; revoked?: boolean }[]>([]);

onMounted(async () => {
  token.value = await apiClient.getToken();
  personalTokens.value = (await apiClient.getPersonalTokens()) ?? [];
});

async function createPersonalToken() {
  tokenPending.value = true;
  try {
    const created = await apiClient.createPersonalToken({ name: tokenName.value });
    createdToken.value = created.token;
    tokenName.value = '';
    personalTokens.value = (await apiClient.getPersonalTokens()) ?? [];
  } finally {
    tokenPending.value = false;
  }
}

async function revokePersonalToken(id: number) {
  await apiClient.revokePersonalToken(id);
  createdToken.value = '';
  personalTokens.value = (await apiClient.getPersonalTokens()) ?? [];
}

const address = `${window.location.protocol}//${window.location.host}${rootPath}`; // port is included in location.host

const usageWithCurl = computed(() => {
  let usage = `export WOODPECKER_SERVER="${address}"\n`;
  usage += `export WOODPECKER_TOKEN="${token.value}"\n`;
  usage += `\n`;
  usage += `curl -i -H "Authorization: Bearer \${WOODPECKER_TOKEN}" "\${WOODPECKER_SERVER}/api/user"`;
  return usage;
});

const usageWithCli = `# woodpecker-cli setup --server ${address}`;

const cliDownload = 'https://github.com/woodpecker-ci/woodpecker/releases';

const resetToken = async () => {
  token.value = await apiClient.resetToken();
  window.location.href = `${address}/logout`;
};

const { t } = useI18n();
useWPTitle(computed(() => [t('user.settings.cli_and_api.cli_and_api'), t('user.settings.settings')]));
</script>
