<template>
  <Settings :title="$t('preview.title')">
    <p v-if="state === 'loading'" class="text-wp-text-alt-100">{{ $t('preview.loading') }}</p>
    <p v-else-if="state === 'off'" class="text-wp-text-100">{{ $t('preview.off') }}</p>
    <p v-else-if="state === 'error'" class="text-wp-text-100">{{ $t('preview.error') }}</p>
    <div v-else class="flex flex-col gap-3">
      <p class="text-wp-text-alt-100">{{ $t('preview.banner') }}</p>
      <section
        v-for="section in previewSections"
        :key="section"
        class="border-wp-background-400 rounded-md border px-3 py-3"
      >
        <h2 class="text-wp-text-100 text-lg">{{ sectionTitle(section) }}</h2>
        <p class="text-wp-text-alt-100 mt-1">{{ $t('preview.fixture_note') }}</p>
      </section>
    </div>
  </Settings>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import Settings from '~/components/layout/Settings.vue';
import useApiClient from '~/compositions/useApiClient';
import { useWPTitle } from '~/compositions/useWPTitle';
import { previewAllowed, previewSections } from '~/lib/features';
import type { PreviewSection } from '~/lib/features';

const { t } = useI18n();
const apiClient = useApiClient();
const state = ref<'loading' | 'ready' | 'off' | 'error'>('loading');

useWPTitle(computed(() => [t('preview.title'), t('admin.settings.settings')]));

function sectionTitle(section: PreviewSection): string {
  switch (section) {
    case 'environments':
      return t('preview.environments');
    case 'artifacts':
      return t('preview.artifacts');
    case 'analytics':
      return t('preview.analytics');
    default:
      return t('preview.fixture_note');
  }
}

onMounted(async () => {
  try {
    const body = await apiClient.useFeature('design_preview');
    state.value = previewAllowed(200, body.mode) ? 'ready' : 'off';
  } catch (caught) {
    const message = caught instanceof Error ? caught.message : '';
    state.value = message.includes('Forbidden') || message.includes('feature is disabled') ? 'off' : 'error';
  }
});
</script>
