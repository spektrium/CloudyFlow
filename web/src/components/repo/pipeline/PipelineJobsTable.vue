<template>
  <section class="border-wp-background-400 bg-wp-background-100 rounded-lg border">
    <header class="border-wp-background-400 flex flex-wrap items-center gap-2 border-b px-4 py-3">
      <span class="text-wp-text-100 text-sm font-medium">{{ $t('repo.pipeline.jobs') }}</span>
      <span class="text-wp-text-alt-100 text-xs">{{ rows.length }}</span>
      <div class="ml-auto flex flex-wrap items-center gap-1">
        <button
          v-for="item in filters"
          :key="item.id"
          type="button"
          class="rounded-full px-2 py-1 text-xs"
          :class="filter === item.id ? 'bg-violet-600 text-white' : 'bg-wp-control-neutral-100 text-wp-text-100'"
          :aria-pressed="filter === item.id"
          @click="filter = item.id"
        >
          {{ $t('repo.pipeline.filter_count', { label: item.label, count: item.count }) }}
        </button>
        <input
          v-model="query"
          type="search"
          class="border-wp-background-400 bg-wp-background-100 text-wp-text-100 w-40 rounded-md border px-2 py-1 text-xs"
          :placeholder="$t('repo.pipeline.search_jobs')"
          :aria-label="$t('repo.pipeline.search_jobs')"
        />
      </div>
    </header>

    <p v-if="visibleRows.length === 0" class="text-wp-text-alt-100 px-4 py-6 text-sm">
      {{ $t('repo.pipeline.no_jobs') }}
    </p>

    <div v-else class="overflow-x-auto">
      <div
        class="text-wp-text-alt-100 border-wp-background-400 grid grid-cols-[minmax(8rem,1.4fr)_minmax(6rem,0.8fr)_minmax(7rem,0.9fr)_6rem] gap-2 border-b px-4 py-2 text-xs"
        role="row"
      >
        <span>{{ $t('repo.pipeline.job') }}</span>
        <span>{{ $t('repo.pipeline.stage_column') }}</span>
        <span>{{ $t('repo.pipeline.job_status') }}</span>
        <span>{{ $t('repo.pipeline.job_duration') }}</span>
      </div>
      <button
        v-for="row in visibleRows"
        :key="row.id"
        type="button"
        class="hover:bg-wp-control-neutral-100 grid w-full grid-cols-[minmax(8rem,1.4fr)_minmax(6rem,0.8fr)_minmax(7rem,0.9fr)_6rem] items-center gap-2 px-4 py-2 text-left"
        :class="{ 'bg-violet-50 dark:bg-violet-950/40': row.stepPid === selectedStepId }"
        :disabled="row.stepPid === null"
        :aria-pressed="row.stepPid === selectedStepId"
        @click="row.stepPid !== null && $emit('select', row.stepPid)"
      >
        <span class="text-wp-text-100 flex min-w-0 items-center gap-2">
          <PipelineStatusIcon :status="row.status" class="shrink-0" />
          <span class="truncate text-sm">{{ row.name }}</span>
        </span>
        <span class="text-wp-text-alt-100 truncate text-sm">{{ row.stage }}</span>
        <span class="text-wp-text-100 truncate text-sm">{{ statusLabel(row.status) }}</span>
        <span class="text-wp-text-alt-100 text-sm">
          <PipelineStepDuration v-if="row.step" :step="row.step" />
          <template v-else>{{ $t('time.not_started') }}</template>
        </span>
      </button>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { useI18n } from 'vue-i18n';

import { usePipelineStatusLabel } from '~/compositions/usePipelineStatusLabel';
import type { Pipeline, PipelineStatus, PipelineStep } from '~/lib/api/types';
import { layoutPipeline, stageGroups } from '~/lib/pipelineGraph';

import PipelineStatusIcon from './PipelineStatusIcon.vue';
import PipelineStepDuration from './PipelineStepDuration.vue';

const props = defineProps<{
  pipeline: Pipeline;
  selectedStepId: number | null;
}>();

defineEmits<{
  select: [stepPid: number];
}>();

type FilterId = 'all' | 'success' | 'failure' | 'running' | 'pending';

const { t } = useI18n();
const statusLabel = usePipelineStatusLabel();
const filter = ref<FilterId>('all');
const query = ref('');

const steps = computed(() => {
  const map = new Map<number, PipelineStep>();
  for (const workflow of props.pipeline.workflows ?? []) {
    for (const step of workflow.children ?? []) {
      map.set(step.pid, step);
    }
  }
  return map;
});

const rows = computed(() =>
  stageGroups(layoutPipeline(props.pipeline)).flatMap((stage) =>
    stage.nodes.map((node) => ({
      id: node.id,
      name: node.name,
      status: node.status,
      stepPid: node.stepPid,
      stage: stage.workflowName ?? t('repo.pipeline.stage', { n: stage.column + 1 }),
      step: node.stepPid === null ? undefined : steps.value.get(node.stepPid),
    })),
  ),
);

const counts = computed(() => ({
  all: rows.value.length,
  success: rows.value.filter((row) => row.status === 'success').length,
  failure: rows.value.filter((row) => isFailure(row.status)).length,
  running: rows.value.filter((row) => row.status === 'running' || row.status === 'started').length,
  pending: rows.value.filter((row) => row.status === 'pending' || row.status === 'blocked').length,
}));

const filters = computed(() => [
  { id: 'all' as const, label: t('repo.pipeline.filter_all'), count: counts.value.all },
  { id: 'success' as const, label: t('repo.pipeline.filter_success'), count: counts.value.success },
  { id: 'failure' as const, label: t('repo.pipeline.filter_failure'), count: counts.value.failure },
  { id: 'running' as const, label: t('repo.pipeline.filter_running'), count: counts.value.running },
  { id: 'pending' as const, label: t('repo.pipeline.filter_pending'), count: counts.value.pending },
]);

const visibleRows = computed(() => {
  const needle = query.value.trim().toLowerCase();
  return rows.value.filter((row) => {
    if (!matchesFilter(row.status, filter.value)) {
      return false;
    }
    return needle === '' || row.name.toLowerCase().includes(needle);
  });
});

function isFailure(status: PipelineStatus) {
  return status === 'failure' || status === 'error' || status === 'killed';
}

function matchesFilter(status: PipelineStatus, current: FilterId) {
  if (current === 'all') {
    return true;
  }
  if (current === 'success') {
    return status === 'success';
  }
  if (current === 'failure') {
    return isFailure(status);
  }
  if (current === 'running') {
    return status === 'running' || status === 'started';
  }
  return status === 'pending' || status === 'blocked';
}
</script>
