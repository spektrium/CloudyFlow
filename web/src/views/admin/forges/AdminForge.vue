<template>
  <Settings :title="$t('forges')" :description="$t('forges_desc')">
    <template #headerActions>
      <Button :text="$t('show_forges')" start-icon="back" :to="{ name: 'admin-settings-forges' }" />
    </template>

    <AdminForgeForm v-if="forge" v-model:forge="forge" :is-saving="isSaving" @submit="saveForge" />
    <section v-if="deliveries.length > 0" class="mt-6">
      <h2 class="mb-2 text-lg">{{ $t('forge_deliveries') }}</h2>
      <ul class="space-y-1 text-sm">
        <li v-for="row in deliveries" :key="row.id">
          {{ row.delivery }} · {{ row.event || row.status }}
        </li>
      </ul>
    </section>
    <div v-else-if="loading" class="flex justify-center">
      <Icon name="spinner" class="animate-spin" />
    </div>
  </Settings>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute } from 'vue-router';

import AdminForgeForm from '~/components/admin/settings/forges/AdminForgeForm.vue';
import Button from '~/components/atomic/Button.vue';
import Icon from '~/components/atomic/Icon.vue';
import Settings from '~/components/layout/Settings.vue';
import useApiClient from '~/compositions/useApiClient';
import { useAsyncAction } from '~/compositions/useAsyncAction';
import useNotifications from '~/compositions/useNotifications';
import type { Forge, ForgeDelivery } from '~/lib/api/types';

const apiClient = useApiClient();
const notifications = useNotifications();
const { t } = useI18n();
const route = useRoute();

const forgeId = computed(() => Number.parseInt(route.params.forgeId.toString(), 10));
const forge = ref<Forge>();
const deliveries = ref<ForgeDelivery[]>([]);
const loading = ref(false);

async function load() {
  loading.value = true;
  forge.value = await apiClient.getForge(forgeId.value);
  deliveries.value = (await apiClient.getForgeDeliveries(forgeId.value)) ?? [];
  loading.value = false;
}

onMounted(load);
watch(forgeId, load);

const { doSubmit: saveForge, isLoading: isSaving } = useAsyncAction(async () => {
  if (!forge.value) {
    throw new Error("Unexpected: Can't get forge");
  }

  await apiClient.updateForge(forge.value);
  notifications.notify({
    title: t('forge_saved'),
    type: 'success',
  });

  await load(); // reload
});
</script>
