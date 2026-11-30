<template>
  <Container full-width class="md:min-h-xs flex grow-0 flex-col gap-4 md:grow md:px-4">
    <div class="flex flex-wrap items-center gap-2">
      <button
        type="button"
        class="rounded-md px-3 py-1 text-sm"
        :class="view === 'graph' ? 'bg-violet-600 text-white' : 'bg-wp-control-neutral-100 text-wp-text-100'"
        :aria-pressed="view === 'graph'"
        @click="view = 'graph'"
      >
        {{ $t('repo.pipeline.graph') }}
      </button>
      <button
        type="button"
        class="rounded-md px-3 py-1 text-sm"
        :class="view === 'list' ? 'bg-violet-600 text-white' : 'bg-wp-control-neutral-100 text-wp-text-100'"
        :aria-pressed="view === 'list'"
        @click="view = 'list'"
      >
        {{ $t('repo.pipeline.classic_view') }}
      </button>
    </div>

    <PipelineWaiting
      :segments="segments"
      :loading="segmentsLoading"
      :failed="segmentsFailed"
      :push="repoPermissions!.push"
      :admin="repoPermissions!.admin"
      :play="playSegment"
      :skip="skipSegment"
      @reload="loadSegments"
    />

    <template v-if="view === 'graph'">
      <div
        v-if="pipeline!.status === 'blocked'"
        class="border-wp-background-400 bg-wp-background-100 rounded-lg border"
      >
        <div class="flex flex-col items-center gap-4 px-4 py-6">
          <Icon name="status-blocked" size="1.5rem" class="h-12 w-12" />
          <span class="text-wp-text-100 text-center text-lg">{{ $t('repo.pipeline.protected.awaits') }}</span>
          <div v-if="repoPermissions!.push" class="flex flex-wrap items-center justify-center gap-2">
            <Button
              color="green"
              :text="$t('repo.pipeline.protected.approve')"
              :is-loading="isApprovingPipeline"
              @click="approvePipeline"
            />
            <Button
              color="red"
              :text="$t('repo.pipeline.protected.decline')"
              :is-loading="isDecliningPipeline"
              @click="declinePipeline"
            />
          </div>
        </div>
      </div>

      <div
        v-else-if="pipeline!.status === 'declined'"
        class="border-wp-background-400 bg-wp-background-100 rounded-lg border"
      >
        <div class="flex flex-col items-center gap-3 px-4 py-6">
          <Icon name="status-declined" size="1.5rem" class="text-wp-error-100 h-12 w-12" />
          <p class="text-wp-text-100 text-lg">{{ $t('repo.pipeline.protected.declined') }}</p>
        </div>
      </div>

      <div v-if="showErrorPanel" class="border-wp-background-400 bg-wp-background-100 rounded-lg border">
        <div class="flex flex-col items-center gap-4 px-4 py-6 text-center">
          <Icon name="status-error" class="text-wp-error-100 h-12 w-12" size="1.5rem" />
          <span class="text-wp-text-100 text-lg">{{ $t('repo.pipeline.we_got_some_errors') }}</span>
          <Button color="red" :text="$t('repo.pipeline.show_errors')" :to="{ name: 'repo-pipeline-errors' }" />
        </div>
      </div>

      <div class="flex flex-wrap gap-3 text-sm">
        <div v-if="pipeline!.branch" class="text-wp-text-100 flex items-center gap-1">
          <Icon name="branch" />
          <span>{{ pipeline!.branch }}</span>
        </div>
        <div v-if="pipeline!.commit" class="text-wp-text-100 flex items-center gap-1">
          <Icon name="commit" />
          <span>{{ pipeline!.commit.slice(0, 8) }}</span>
        </div>
        <span v-if="pipeline!.author" class="text-wp-text-alt-100">{{ pipeline!.author }}</span>
      </div>

      <div class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-2">
          <div class="text-wp-text-alt-100 text-xs">{{ $t('repo.pipeline.summary_status') }}</div>
          <div class="text-wp-text-100 mt-1 flex items-center gap-2 text-sm">
            <PipelineStatusIcon :status="pipeline!.status" />
            <span>{{ statusLabel(pipeline!.status) }}</span>
          </div>
        </div>
        <div class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-2">
          <div class="text-wp-text-alt-100 text-xs">{{ $t('repo.pipeline.summary_duration') }}</div>
          <div class="text-wp-text-100 mt-1 text-sm">{{ duration }}</div>
        </div>
        <div class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-2">
          <div class="text-wp-text-alt-100 text-xs">{{ $t('repo.pipeline.summary_stages') }}</div>
          <div class="text-wp-text-100 mt-1 text-sm">{{ stageCount }}</div>
        </div>
        <div class="border-wp-background-400 bg-wp-background-100 rounded-lg border px-3 py-2">
          <div class="text-wp-text-alt-100 text-xs">{{ $t('repo.pipeline.summary_jobs') }}</div>
          <div class="text-wp-text-100 mt-1 text-sm">{{ jobCount }}</div>
        </div>
      </div>

      <div class="flex min-h-0 flex-col gap-4 xl:flex-row xl:items-start">
        <div class="flex min-w-0 flex-1 flex-col gap-4">
          <PipelineGraph :pipeline="pipeline!" :selected-step-id="selectedStepId" @select="selectedStepId = $event" />
          <PipelineJobsTable
            :pipeline="pipeline!"
            :selected-step-id="selectedStepId"
            @select="selectedStepId = $event"
          />
        </div>
        <div class="relative h-96 w-full shrink-0 xl:sticky xl:top-4 xl:h-[calc(100dvh-14rem)] xl:w-[28rem]">
          <PipelineLog
            v-if="selectedStepId !== null && !showErrorPanel"
            v-model:step-id="selectedStepId"
            :pipeline="pipeline!"
            :heading="selectedStep ? $t('repo.pipeline.job_output', { name: selectedStep.name }) : undefined"
          />
          <div
            v-else
            class="border-wp-background-400 text-wp-text-alt-100 flex h-full items-center justify-center rounded-lg border px-4 text-center text-sm"
          >
            {{ $t('repo.pipeline.select_job') }}
          </div>
        </div>
      </div>
    </template>

    <div v-else class="flex min-h-0 w-full grow flex-wrap-reverse md:flex-nowrap md:gap-4">
      <PipelineStepList
        v-model:selected-step-id="selectedStepId"
        :class="{ 'hidden md:flex': pipeline!.status === 'blocked' }"
        :pipeline="pipeline!"
      />

      <div class="relative flex grow basis-full items-start justify-center md:basis-auto">
        <div v-if="showErrorPanel" class="mb-4 w-full md:mb-auto">
          <Panel>
            <div class="flex flex-col items-center gap-4 text-center">
              <Icon name="status-error" class="text-wp-error-100 h-16 w-16" size="1.5rem" />
              <span class="text-xl">{{ $t('repo.pipeline.we_got_some_errors') }}</span>
              <Button color="red" :text="$t('repo.pipeline.show_errors')" :to="{ name: 'repo-pipeline-errors' }" />
            </div>
          </Panel>
        </div>

        <div v-else-if="pipeline!.status === 'blocked'" class="mb-4 w-full md:mb-auto">
          <Panel>
            <div class="flex flex-col items-center gap-4">
              <Icon name="status-blocked" size="1.5rem" class="h-16 w-16" />
              <span class="text-xl">{{ $t('repo.pipeline.protected.awaits') }}</span>
              <div v-if="repoPermissions!.push" class="flex flex-wrap items-center justify-center gap-2">
                <Button
                  color="green"
                  :text="$t('repo.pipeline.protected.approve')"
                  :is-loading="isApprovingPipeline"
                  @click="approvePipeline"
                />
                <Button
                  color="red"
                  :text="$t('repo.pipeline.protected.decline')"
                  :is-loading="isDecliningPipeline"
                  @click="declinePipeline"
                />
              </div>
            </div>
          </Panel>
        </div>

        <div v-else-if="pipeline!.status === 'declined'" class="mb-4 w-full md:mb-auto">
          <Panel>
            <div class="flex flex-col items-center gap-4">
              <Icon name="status-declined" size="1.5rem" class="text-wp-error-100 h-16 w-16" />
              <p class="text-xl">{{ $t('repo.pipeline.protected.declined') }}</p>
            </div>
          </Panel>
        </div>

        <PipelineLog v-else-if="selectedStepId !== null" v-model:step-id="selectedStepId" :pipeline="pipeline!" />
      </div>
    </div>
  </Container>
</template>

<script lang="ts" setup>
import { useStorage } from '@vueuse/core';
import { computed, ref, toRef, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';

import Button from '~/components/atomic/Button.vue';
import Icon from '~/components/atomic/Icon.vue';
import Container from '~/components/layout/Container.vue';
import Panel from '~/components/layout/Panel.vue';
import PipelineGraph from '~/components/repo/pipeline/PipelineGraph.vue';
import PipelineJobsTable from '~/components/repo/pipeline/PipelineJobsTable.vue';
import PipelineLog from '~/components/repo/pipeline/PipelineLog.vue';
import PipelineStatusIcon from '~/components/repo/pipeline/PipelineStatusIcon.vue';
import PipelineStepList from '~/components/repo/pipeline/PipelineStepList.vue';
import PipelineWaiting from '~/components/repo/pipeline/PipelineWaiting.vue';
import useApiClient from '~/compositions/useApiClient';
import { useAsyncAction } from '~/compositions/useAsyncAction';
import { requiredInject } from '~/compositions/useInjectProvide';
import useNotifications from '~/compositions/useNotifications';
import usePipeline from '~/compositions/usePipeline';
import { usePipelineStatusLabel } from '~/compositions/usePipelineStatusLabel';
import { useWPTitle } from '~/compositions/useWPTitle';
import type { PipelineStep } from '~/lib/api/types';
import type { PipelineSegment } from '~/lib/segmentPlay';
import { layoutPipeline, stageGroups } from '~/lib/pipelineGraph';
import { anyStepStarted, pipelineHasErrorsToShow, pipelineHasNonWarningErrors } from '~/lib/pipeline';

const props = defineProps<{
  stepId?: string | null;
}>();

const apiClient = useApiClient();
const router = useRouter();
const route = useRoute();
const notifications = useNotifications();
const i18n = useI18n();
const statusLabel = usePipelineStatusLabel();

const pipeline = requiredInject('pipeline');
const repo = requiredInject('repo');
const repoPermissions = requiredInject('repo-permissions');
const { duration } = usePipeline(pipeline);

const storedView = useStorage('cloudyflow:pipeline-view', 'graph');
const view = computed({
  get: () => (storedView.value === 'list' ? 'list' : 'graph'),
  set: (value: 'graph' | 'list') => {
    storedView.value = value;
  },
});

const stepId = toRef(props, 'stepId');

const defaultStepId = computed(() => pipeline.value?.workflows?.[0]?.children?.[0]?.pid ?? null);

const graph = computed(() => stageGroups(layoutPipeline(pipeline.value ?? { workflows: [] })));
const stageCount = computed(() => graph.value.length);
const jobCount = computed(() => graph.value.reduce((total, stage) => total + stage.nodes.length, 0));

// Replace the log view with the error panel for parse errors, or for workflow
// runtime errors when no step produced logs yet. If steps already ran (e.g.
// the error happened during cleanup), keep the logs accessible; the errors
// tab still points to the details.
const showErrorPanel = computed(() =>
  anyStepStarted(pipeline.value)
    ? pipelineHasNonWarningErrors(pipeline.value)
    : pipelineHasErrorsToShow(pipeline.value),
);

const selectedStepId = computed({
  get() {
    if (stepId.value !== '' && stepId.value !== null && stepId.value !== undefined) {
      const id = Number.parseInt(stepId.value, 10);

      let step = pipeline.value.workflows?.find((workflow) => workflow.pid === id)?.children?.[0];
      if (step) {
        return step.pid;
      }

      step = pipeline.value?.workflows?.reduce(
        (prev, p) => prev || p.children?.find((c) => c.pid === id),
        undefined as PipelineStep | undefined,
      );
      if (step) {
        return step.pid;
      }

      // return fallback if step-id is provided, but step cannot be found
      return defaultStepId.value;
    }

    // is opened on >= md-screen
    if (window.innerWidth > 768) {
      return defaultStepId.value;
    }

    return null;
  },
  set(_selectedStepId: number | null) {
    if (_selectedStepId === null) {
      router.replace({ params: { ...route.params, stepId: '' } });
      return;
    }

    router.replace({ params: { ...route.params, stepId: `${_selectedStepId}` } });
  },
});

const selectedStep = computed(() => {
  if (selectedStepId.value === null) {
    return undefined;
  }
  for (const workflow of pipeline.value?.workflows ?? []) {
    const step = workflow.children?.find((child) => child.pid === selectedStepId.value);
    if (step) {
      return step;
    }
  }
  return undefined;
});

const { doSubmit: approvePipeline, isLoading: isApprovingPipeline } = useAsyncAction(async () => {
  await apiClient.approvePipeline(repo.value.id, `${pipeline.value.number}`);
  notifications.notify({ title: i18n.t('repo.pipeline.protected.approve_success'), type: 'success' });
});

const { doSubmit: declinePipeline, isLoading: isDecliningPipeline } = useAsyncAction(async () => {
  await apiClient.declinePipeline(repo.value.id, `${pipeline.value.number}`);
  notifications.notify({ title: i18n.t('repo.pipeline.protected.decline_success'), type: 'success' });
});

const segments = ref<PipelineSegment[] | null>(null);
const segmentsLoading = ref(false);
const segmentsFailed = ref(false);

async function loadSegments() {
  const repoId = repo.value.id;
  const number = pipeline.value.number;
  segmentsLoading.value = true;
  segmentsFailed.value = false;
  try {
    const rows = await apiClient.getPipelineSegments(repoId, number);
    if (repo.value.id === repoId && pipeline.value.number === number) {
      segments.value = rows;
    }
  } catch {
    if (repo.value.id === repoId && pipeline.value.number === number) {
      segmentsFailed.value = true;
    }
  } finally {
    if (repo.value.id === repoId && pipeline.value.number === number) {
      segmentsLoading.value = false;
    }
  }
}

async function playSegment(segment: PipelineSegment, inputs: Record<string, string>, key: string) {
  await apiClient.playPipelineSegment(repo.value.id, pipeline.value.number, segment.id, inputs, key);
  notifications.notify({ title: i18n.t('repo.pipeline.segment_played'), type: 'success' });
  await loadSegments();
}

async function skipSegment(segment: PipelineSegment, key: string) {
  await apiClient.skipPipelineSegment(repo.value.id, pipeline.value.number, segment.id, key);
  notifications.notify({ title: i18n.t('repo.pipeline.segment_skipped'), type: 'success' });
  await loadSegments();
}

watch(
  () => [repo.value?.id, pipeline.value?.number, pipeline.value?.updated] as const,
  () => {
    if (repo.value && pipeline.value) {
      void loadSegments();
    }
  },
  { immediate: true },
);

useWPTitle(
  computed(() => [
    i18n.t('repo.pipeline.graph'),
    i18n.t('repo.pipeline.pipeline', { pipelineId: pipeline.value.number }),
    repo.value.full_name,
  ]),
);
</script>
