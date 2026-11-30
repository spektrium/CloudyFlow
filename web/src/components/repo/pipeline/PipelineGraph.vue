<template>
  <section class="border-wp-background-400 bg-wp-background-100 rounded-lg border">
    <header class="border-wp-background-400 flex flex-wrap items-center gap-2 border-b px-4 py-3">
      <span class="text-wp-text-100 text-sm font-medium">{{ $t('repo.pipeline.graph') }}</span>
      <div class="ml-auto flex flex-wrap items-center gap-2">
        <div class="border-wp-background-400 flex rounded-md border p-0.5">
          <button
            type="button"
            class="rounded px-2 py-1 text-xs"
            :class="mode === 'graph' ? 'bg-violet-600 text-white' : 'text-wp-text-100'"
            :aria-pressed="mode === 'graph'"
            @click="mode = 'graph'"
          >
            {{ $t('repo.pipeline.graph') }}
          </button>
          <button
            type="button"
            class="rounded px-2 py-1 text-xs"
            :class="mode === 'timeline' ? 'bg-violet-600 text-white' : 'text-wp-text-100'"
            :aria-pressed="mode === 'timeline'"
            @click="mode = 'timeline'"
          >
            {{ $t('repo.pipeline.timeline') }}
          </button>
          <button
            type="button"
            class="rounded px-2 py-1 text-xs"
            :class="mode === 'list' ? 'bg-violet-600 text-white' : 'text-wp-text-100'"
            :aria-pressed="mode === 'list'"
            @click="mode = 'list'"
          >
            {{ $t('repo.pipeline.list_view') }}
          </button>
        </div>
        <div v-if="mode === 'graph'" class="flex items-center gap-1">
          <button type="button" class="text-wp-text-100 rounded px-2 py-1 text-xs" @click="zoomOut">
            {{ $t('repo.pipeline.zoom_out') }}
          </button>
          <span class="text-wp-text-alt-100 w-12 text-center text-xs">{{
            $t('repo.pipeline.zoom_level', { percent: zoomPercent })
          }}</span>
          <button type="button" class="text-wp-text-100 rounded px-2 py-1 text-xs" @click="zoomIn">
            {{ $t('repo.pipeline.zoom_in') }}
          </button>
          <button type="button" class="text-wp-text-100 rounded px-2 py-1 text-xs" @click="scale = 1">
            {{ $t('repo.pipeline.zoom_reset') }}
          </button>
        </div>
      </div>
    </header>

    <p v-if="layout.nodes.length === 0" class="text-wp-text-alt-100 px-4 py-8 text-sm">
      {{ $t('repo.pipeline.graph_empty') }}
    </p>

    <div v-else-if="mode === 'list'" class="divide-wp-background-400 divide-y">
      <button
        v-for="node in layout.nodes"
        :key="node.id"
        type="button"
        class="hover:bg-wp-control-neutral-100 flex w-full items-center gap-3 px-4 py-2 text-left"
        :class="{ 'bg-violet-50 dark:bg-violet-950/40': node.stepPid === selectedStepId }"
        :disabled="node.stepPid === null"
        :aria-pressed="node.stepPid === selectedStepId"
        :title="node.stepPid === null ? $t('repo.pipeline.workflow_pending') : undefined"
        @click="choose(node.stepPid)"
      >
        <PipelineStatusIcon :status="node.status" />
        <span class="text-wp-text-100 min-w-0 flex-1 truncate text-sm">{{ node.name }}</span>
        <span class="text-wp-text-alt-100 text-xs">{{ statusLabel(node.status) }}</span>
      </button>
    </div>

    <div v-else-if="mode === 'timeline'" class="flex flex-col gap-2 px-4 py-3">
      <div v-if="timeline.start > 0" class="text-wp-text-alt-100 flex justify-between text-xs">
        <span>{{ formatAxis(timeline.start) }}</span>
        <span>{{ formatAxis(timeline.end) }}</span>
      </div>
      <div
        v-for="item in timeline.items"
        :key="item.id"
        class="grid grid-cols-[minmax(0,12rem)_1fr] items-center gap-3"
      >
        <button
          type="button"
          class="flex min-w-0 items-center gap-2 text-left"
          :disabled="item.stepPid === null"
          :aria-pressed="item.stepPid === selectedStepId"
          @click="choose(item.stepPid)"
        >
          <PipelineStatusIcon :status="item.status" class="shrink-0" />
          <span class="text-wp-text-100 truncate text-sm">{{ item.name }}</span>
        </button>
        <div class="bg-wp-background-200 relative h-7 rounded">
          <div
            v-if="item.offset !== undefined && item.duration !== undefined"
            class="absolute top-1 bottom-1 rounded"
            :class="barClass(item.status)"
            :style="barStyle(item)"
            data-timeline-bar="true"
          />
          <span v-else class="text-wp-text-alt-100 absolute inset-0 flex items-center px-2 text-xs">
            {{ $t('repo.pipeline.timeline_no_bar') }}
          </span>
        </div>
      </div>
    </div>

    <div v-else class="overflow-auto p-4">
      <div :style="{ width: `${scaledWidth}px`, height: `${scaledHeight}px` }">
        <div
          class="relative"
          :style="{
            width: `${layout.width}px`,
            height: `${layout.height}px`,
            transform: `scale(${scale})`,
            transformOrigin: 'top left',
          }"
        >
          <svg
            class="pointer-events-none absolute inset-0"
            :width="layout.width"
            :height="layout.height"
            aria-hidden="true"
          >
            <defs>
              <marker :id="markerId" markerWidth="8" markerHeight="8" refX="8" refY="4" orient="auto">
                <path d="M0,0 L8,4 L0,8 Z" fill="currentColor" />
              </marker>
              <marker :id="markerActiveId" markerWidth="8" markerHeight="8" refX="8" refY="4" orient="auto">
                <path d="M0,0 L8,4 L0,8 Z" fill="#7c3aed" />
              </marker>
            </defs>
            <path
              v-for="edge in layout.edges"
              :key="`${edge.from}-${edge.to}`"
              :d="edge.path"
              fill="none"
              :stroke="edgeActive(edge) ? '#7c3aed' : 'currentColor'"
              :stroke-width="edgeActive(edge) ? 2.5 : 1.5"
              :marker-end="`url(#${edgeActive(edge) ? markerActiveId : markerId})`"
              :data-edge-active="edgeActive(edge) ? 'true' : 'false'"
              class="text-wp-text-alt-100"
            />
          </svg>

          <div
            v-for="stage in stages"
            :key="stage.column"
            class="absolute rounded-lg border"
            :class="stageClass(stage.nodes)"
            :style="frameStyle(stage)"
          >
            <div class="flex items-center justify-between gap-2 px-2 pt-1.5">
              <span class="text-wp-text-100 truncate text-sm font-medium">{{ stageTitle(stage) }}</span>
              <span class="text-wp-text-alt-100 shrink-0 text-xs">{{
                $t('repo.pipeline.stage_progress', { done: succeeded(stage.nodes), total: stage.nodes.length })
              }}</span>
            </div>
          </div>

          <button
            v-for="node in layout.nodes"
            :key="node.id"
            type="button"
            class="bg-wp-background-100 absolute flex items-center gap-2 rounded-md border px-2 text-left"
            :class="
              node.stepPid === selectedStepId ? 'border-violet-400 ring-2 ring-violet-500' : 'border-wp-background-400'
            "
            :style="{ left: `${node.x}px`, top: `${node.y}px`, width: `${cardWidth}px`, height: `${cardHeight}px` }"
            :disabled="node.stepPid === null"
            :aria-pressed="node.stepPid === selectedStepId"
            :title="node.stepPid === null ? $t('repo.pipeline.workflow_pending') : undefined"
            @click="choose(node.stepPid)"
          >
            <PipelineStatusIcon :status="node.status" class="shrink-0" />
            <span class="min-w-0 flex-1">
              <span class="text-wp-text-100 block truncate text-sm">{{ node.name }}</span>
              <span class="text-wp-text-alt-100 block truncate text-xs">{{ statusLabel(node.status) }}</span>
            </span>
            <PipelineStepDuration
              v-if="node.stepPid !== null && steps.get(node.stepPid)"
              :step="steps.get(node.stepPid)"
            />
          </button>
        </div>
      </div>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { computed, onBeforeUnmount, ref, useId, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import { usePipelineStatusLabel } from '~/compositions/usePipelineStatusLabel';
import type { Pipeline, PipelineStatus, PipelineStep } from '~/lib/api/types';
import type { GraphEdge, GraphNode, StageGroup, TimelineItem } from '~/lib/pipelineGraph';
import {
  CARD_H,
  CARD_W,
  edgeTouches,
  layoutPipeline,
  layoutTimeline,
  stageFrame,
  stageGroups,
} from '~/lib/pipelineGraph';

import PipelineStatusIcon from './PipelineStatusIcon.vue';
import PipelineStepDuration from './PipelineStepDuration.vue';

const props = defineProps<{
  pipeline: Pipeline;
  selectedStepId: number | null;
}>();

const emit = defineEmits<{
  select: [stepPid: number];
}>();

const { t } = useI18n();
const statusLabel = usePipelineStatusLabel();
const mode = ref<'graph' | 'timeline' | 'list'>('graph');
const scale = ref(1);
const nowSeconds = ref(Math.floor(Date.now() / 1000));
let clock: ReturnType<typeof setInterval> | undefined;

const rawId = useId().replace(/\W/g, '');
const markerId = `edge-${rawId}`;
const markerActiveId = `edge-active-${rawId}`;

const layout = computed(() => layoutPipeline(props.pipeline));
const stages = computed(() => stageGroups(layout.value));
const timeline = computed(() => layoutTimeline(props.pipeline, nowSeconds.value));
const zoomPercent = computed(() => Math.round(scale.value * 100));
const scaledWidth = computed(() => Math.ceil(layout.value.width * scale.value));
const scaledHeight = computed(() => Math.ceil(layout.value.height * scale.value));
const cardWidth = CARD_W;
const cardHeight = CARD_H;
const selectedNodeId = computed(() => layout.value.nodes.find((node) => node.stepPid === props.selectedStepId)?.id);

const steps = computed(() => {
  const map = new Map<number, PipelineStep>();
  for (const workflow of props.pipeline.workflows ?? []) {
    for (const step of workflow.children ?? []) {
      map.set(step.pid, step);
    }
  }
  return map;
});

watch(mode, syncClock, { immediate: true });
onBeforeUnmount(stopClock);

function syncClock() {
  stopClock();
  if (mode.value !== 'timeline') {
    return;
  }
  nowSeconds.value = Math.floor(Date.now() / 1000);
  clock = setInterval(() => {
    nowSeconds.value = Math.floor(Date.now() / 1000);
  }, 1000);
}

function stopClock() {
  if (clock) {
    clearInterval(clock);
    clock = undefined;
  }
}

function zoomIn() {
  scale.value = Math.min(1.5, Math.round((scale.value + 0.1) * 10) / 10);
}

function zoomOut() {
  scale.value = Math.max(0.7, Math.round((scale.value - 0.1) * 10) / 10);
}

function choose(stepPid: number | null) {
  if (stepPid !== null) {
    emit('select', stepPid);
  }
}

function stageTitle(stage: StageGroup) {
  return stage.workflowName ?? t('repo.pipeline.stage', { n: stage.column + 1 });
}

function succeeded(nodes: GraphNode[]) {
  return nodes.filter((node) => node.status === 'success').length;
}

function stageClass(nodes: GraphNode[]) {
  if (nodes.some((node) => isFailed(node.status))) {
    return 'border-red-200 bg-red-50/80 dark:border-red-900/60 dark:bg-red-950/30';
  }
  if (nodes.some((node) => node.status === 'running' || node.status === 'started')) {
    return 'border-sky-200 bg-sky-50/80 dark:border-sky-900/60 dark:bg-sky-950/30';
  }
  if (nodes.length > 0 && nodes.every((node) => node.status === 'success' || node.status === 'skipped')) {
    return 'border-emerald-200 bg-emerald-50/70 dark:border-emerald-900/60 dark:bg-emerald-950/20';
  }
  return 'border-wp-background-400 bg-wp-background-200/60';
}

function isFailed(status: PipelineStatus) {
  return status === 'failure' || status === 'error' || status === 'killed';
}

function edgeActive(edge: GraphEdge) {
  return edgeTouches(edge, selectedNodeId.value);
}

function frameStyle(stage: StageGroup) {
  const frame = stageFrame(stage);
  return {
    left: `${frame.x}px`,
    top: `${frame.y}px`,
    width: `${frame.width}px`,
    height: `${frame.height}px`,
  };
}

function barStyle(item: TimelineItem) {
  const span = timeline.value.end - timeline.value.start;
  if (item.offset === undefined || item.duration === undefined) {
    return undefined;
  }
  if (span <= 0) {
    return { left: '0%', width: '2px' };
  }
  return {
    left: `${(item.offset / span) * 100}%`,
    width: item.duration === 0 ? '2px' : `${(item.duration / span) * 100}%`,
  };
}

function barClass(status: PipelineStatus) {
  if (status === 'success') {
    return 'bg-emerald-500';
  }
  if (isFailed(status)) {
    return 'bg-red-500';
  }
  if (status === 'running' || status === 'started') {
    return 'bg-sky-500';
  }
  return 'bg-amber-500';
}

function formatAxis(unix: number) {
  return new Date(unix * 1000).toLocaleString();
}
</script>
