<template>
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-4 p-4 md:p-6">
    <h1 class="text-wp-text-100 text-xl font-semibold">{{ $t('pipelines_page.title') }}</h1>
    <p class="text-wp-text-alt-100 text-sm">{{ $t('overview.feed_note') }}</p>

    <p v-if="loading" class="text-wp-text-alt-100 text-sm">{{ $t('repo.pipeline.loading') }}</p>
    <p v-else-if="failed" class="text-wp-error-100 text-sm">{{ $t('overview.load_error') }}</p>
    <p v-else-if="sorted.length === 0" class="text-wp-text-alt-100 text-sm">{{ $t('pipelines_page.empty') }}</p>
    <div v-else class="flex flex-col gap-2">
      <PipelineFeedRow
        v-for="pipeline in sorted"
        :key="`${pipeline.repo_id}-${pipeline.number}`"
        :pipeline="pipeline"
      />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import PipelineFeedRow from '~/components/overview/PipelineFeedRow.vue';
import usePipelineFeed from '~/compositions/usePipelineFeed';
import { useWPTitle } from '~/compositions/useWPTitle';

const { t } = useI18n();
useWPTitle(computed(() => [t('pipelines_page.title')]));

const feed = usePipelineFeed();
const loading = ref(true);
const failed = ref(false);
const sorted = feed.sortedPipelines;

onMounted(async () => {
  try {
    await feed.load();
  } catch {
    failed.value = true;
  } finally {
    loading.value = false;
  }
});
</script>
