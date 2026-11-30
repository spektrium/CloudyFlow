<template>
  <Settings :title="$t('info')">
    <div class="flex flex-col items-center gap-4">
      <svg viewBox="0 0 24 24" class="fill-wp-text-200 h-32 w-32" aria-hidden="true">
        <path d="M12 2 22 12 12 22 2 12Z" />
      </svg>

      <i18n-t keypath="running_version" tag="p" class="text-center text-xl">
        <span class="font-bold">{{ version?.current }}</span>
      </i18n-t>
    </div>
  </Settings>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';

import Settings from '~/components/layout/Settings.vue';
import { useVersion } from '~/compositions/useVersion';
import { useWPTitle } from '~/compositions/useWPTitle';

const version = useVersion();

const { t } = useI18n();
useWPTitle(computed(() => [t('info'), t('admin.settings.settings')]));
</script>
