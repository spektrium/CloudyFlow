<template>
  <Settings :title="$t('features.title')" :description="$t('features.description')">
    <p v-if="loading" class="text-wp-text-alt-100">{{ $t('features.loading') }}</p>
    <p v-else-if="loadError" class="text-wp-text-100">{{ $t('features.error') }}</p>
    <p v-else-if="features.length === 0" class="text-wp-text-alt-100">{{ $t('features.empty') }}</p>
    <ul v-else class="flex flex-col gap-3">
      <li
        v-for="feature in features"
        :key="feature.key"
        class="border-wp-background-400 flex flex-wrap items-center justify-between gap-3 rounded-md border px-3 py-3"
      >
        <div>
          <p class="text-wp-text-100">{{ featureName(t, feature.key) }}</p>
          <p class="text-wp-text-alt-100 text-sm">{{ featureStatus(t, feature.status) }}</p>
        </div>
        <Checkbox
          :model-value="feature.enabled"
          :disabled="!feature.toggleable || pendingKey === feature.key"
          :label="$t('features.enabled')"
          @update:model-value="onToggle(feature, $event)"
        />
      </li>
    </ul>
    <p v-if="message" class="text-wp-text-alt-100 mt-3">{{ message }}</p>
    <router-link
      v-if="previewOn"
      :to="{ name: 'admin-preview' }"
      class="text-wp-link-100 hover:text-wp-link-200 mt-4 inline-block underline"
    >
      {{ $t('features.open_preview') }}
    </router-link>
  </Settings>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import Checkbox from '~/components/form/Checkbox.vue';
import Settings from '~/components/layout/Settings.vue';
import useApiClient from '~/compositions/useApiClient';
import { useWPTitle } from '~/compositions/useWPTitle';
import { featureName, featureStatus } from '~/lib/features';
import type { Feature } from '~/lib/api/types';

const { t } = useI18n();
const apiClient = useApiClient();
const features = ref<Feature[]>([]);
const loading = ref(true);
const loadError = ref(false);
const message = ref('');
const pendingKey = ref('');

const previewOn = computed(() => features.value.some((feature) => feature.key === 'design_preview' && feature.enabled));

useWPTitle(computed(() => [t('features.title'), t('admin.settings.settings')]));

onMounted(async () => {
  await load();
});

async function load() {
  loading.value = true;
  loadError.value = false;
  try {
    features.value = (await apiClient.getFeatures()) ?? [];
  } catch {
    loadError.value = true;
    features.value = [];
  } finally {
    loading.value = false;
  }
}

async function onToggle(feature: Feature, enabled: boolean) {
  if (!feature.toggleable) {
    return;
  }
  pendingKey.value = feature.key;
  message.value = '';
  try {
    const saved = await apiClient.updateFeature(feature.key, enabled);
    features.value = features.value.map((row) => (row.key === saved.key ? saved : row));
    message.value = t('features.saved');
  } catch {
    message.value = t('features.rejected');
  } finally {
    pendingKey.value = '';
  }
}
</script>
