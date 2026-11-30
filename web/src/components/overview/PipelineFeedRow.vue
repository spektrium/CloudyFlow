<template>
  <router-link
    :to="{ name: 'repo-pipeline', params: { repoId: pipeline.repo_id, pipelineId: pipeline.number } }"
    class="border-wp-background-400 bg-wp-background-100 hover:bg-wp-control-neutral-100 flex items-center gap-3 rounded-lg border px-3 py-2"
  >
    <PipelineStatusIcon :status="pipeline.status" />
    <div class="min-w-0 flex-1">
      <div class="text-wp-text-100 truncate text-sm">{{ repo?.full_name }}</div>
      <RenderMarkdown class="text-wp-text-alt-100 truncate text-xs" :content="shortMessage" :title="message" inline />
      <div class="text-wp-text-alt-100 mt-1 text-xs">
        {{ $t('repo.pipeline.pipeline', { pipelineId: pipeline.number }) }}
      </div>
    </div>
    <span class="text-wp-text-alt-100 shrink-0 text-xs">{{ since }}</span>
  </router-link>
</template>

<script lang="ts" setup>
import { computed, toRef } from 'vue';

import RenderMarkdown from '~/components/atomic/RenderMarkdown.vue';
import PipelineStatusIcon from '~/components/repo/pipeline/PipelineStatusIcon.vue';
import usePipeline from '~/compositions/usePipeline';
import type { PipelineFeed } from '~/lib/api/types';
import { useRepoStore } from '~/store/repos';

const props = defineProps<{
  pipeline: PipelineFeed;
}>();

const pipeline = toRef(props, 'pipeline');
const repo = useRepoStore().getRepo(computed(() => pipeline.value.repo_id));
const { since, shortMessage, message } = usePipeline(pipeline);
</script>
