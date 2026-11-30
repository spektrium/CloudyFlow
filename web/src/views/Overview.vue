<template>
  <div class="mx-auto flex w-full max-w-5xl flex-col gap-4 p-4 md:p-6">
    <div>
      <h1 class="text-wp-text-100 text-xl font-semibold">{{ $t('overview.title') }}</h1>
      <p class="text-wp-text-alt-100 mt-1 text-sm">{{ $t('overview.feed_note') }}</p>
    </div>

    <p v-if="loading" class="text-wp-text-alt-100 text-sm">{{ $t('repo.pipeline.loading') }}</p>
    <p v-else-if="failed" class="text-wp-error-100 text-sm">{{ $t('overview.load_error') }}</p>

    <template v-else>
      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <button
          type="button"
          class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-3 text-left"
          :class="{ 'ring-2 ring-violet-500': filter === 'active' }"
          :aria-pressed="filter === 'active'"
          @click="filter = 'active'"
        >
          <div class="text-wp-text-alt-100 text-xs">{{ $t('overview.active') }}</div>
          <div class="text-wp-text-100 mt-1 text-2xl font-semibold">{{ activePipelines.length }}</div>
        </button>
        <button
          type="button"
          class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-3 text-left"
          :class="{ 'ring-2 ring-violet-500': filter === 'failed' }"
          :aria-pressed="filter === 'failed'"
          @click="filter = 'failed'"
        >
          <div class="text-wp-text-alt-100 text-xs">{{ $t('overview.failed') }}</div>
          <div class="text-wp-text-100 mt-1 text-2xl font-semibold">{{ failedCount }}</div>
        </button>
        <button
          type="button"
          class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-3 text-left"
          :class="{ 'ring-2 ring-violet-500': filter === 'blocked' }"
          :aria-pressed="filter === 'blocked'"
          @click="filter = 'blocked'"
        >
          <div class="text-wp-text-alt-100 text-xs">{{ $t('overview.blocked') }}</div>
          <div class="text-wp-text-100 mt-1 text-2xl font-semibold">{{ blockedCount }}</div>
        </button>
        <router-link
          :to="{ name: 'repos' }"
          class="border-wp-background-400 bg-wp-background-100 flex flex-col justify-center rounded-lg border px-3 py-3"
        >
          <span class="text-wp-text-100 text-sm font-medium">{{ $t('overview.open_repos') }}</span>
        </router-link>
      </div>

      <div class="flex items-center justify-between gap-2">
        <button
          type="button"
          class="text-wp-text-100 text-sm font-medium"
          :aria-pressed="filter === 'all'"
          @click="filter = 'all'"
        >
          {{ $t('overview.recent') }}
        </button>
        <router-link :to="{ name: 'pipelines' }" class="text-sm text-violet-700 hover:underline dark:text-violet-300">
          {{ $t('overview.view_all') }}
        </router-link>
      </div>

      <p v-if="visible.length === 0" class="text-wp-text-alt-100 text-sm">{{ $t('overview.empty') }}</p>
      <div v-else class="flex flex-col gap-2">
        <PipelineFeedRow
          v-for="pipeline in visible"
          :key="`${pipeline.repo_id}-${pipeline.number}`"
          :pipeline="pipeline"
        />
      </div>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import PipelineFeedRow from '~/components/overview/PipelineFeedRow.vue';
import usePipelineFeed from '~/compositions/usePipelineFeed';
import { useWPTitle } from '~/compositions/useWPTitle';

const { t } = useI18n();
useWPTitle(computed(() => [t('overview.title')]));

const feed = usePipelineFeed();
const loading = ref(true);
const failed = ref(false);
const filter = ref<'all' | 'active' | 'failed' | 'blocked'>('all');

const sorted = feed.sortedPipelines;
const activePipelines = feed.activePipelines;

const failedCount = computed(
  () => sorted.value.filter((pipeline) => ['failure', 'error', 'killed'].includes(pipeline.status)).length,
);
const blockedCount = computed(() => sorted.value.filter((pipeline) => pipeline.status === 'blocked').length);

const visible = computed(() => {
  const source = sorted.value.filter((pipeline) => {
    if (filter.value === 'active') {
      return ['pending', 'running', 'started'].includes(pipeline.status);
    }
    if (filter.value === 'failed') {
      return ['failure', 'error', 'killed'].includes(pipeline.status);
    }
    if (filter.value === 'blocked') {
      return pipeline.status === 'blocked';
    }
    return true;
  });
  return source.slice(0, 8);
});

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
