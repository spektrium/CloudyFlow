import { shallowMount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import { createI18n } from 'vue-i18n';

import PipelineGraph from '~/components/repo/pipeline/PipelineGraph.vue';
import { WebhookEvents } from '~/lib/api/types';
import type { Pipeline } from '~/lib/api/types';

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  fallbackLocale: 'en',
  missingWarn: false,
  fallbackWarn: false,
  messages: {
    en: {
      repo: {
        pipeline: {
          graph: 'Pipeline graph',
          list_view: 'List',
          graph_empty: 'Empty',
          stage: 'Stage {n}',
          stage_progress: '{done}/{total}',
          zoom_in: 'Zoom in',
          zoom_out: 'Zoom out',
          zoom_reset: 'Reset',
          zoom_level: '{percent}%',
          timeline: 'Timeline',
          timeline_no_bar: 'No recorded duration',
          workflow_pending: 'Pending workflow',
          status: {
            blocked: 'blocked',
            declined: 'declined',
            error: 'error',
            failure: 'failure',
            killed: 'killed',
            pending: 'pending',
            running: 'running',
            skipped: 'skipped',
            canceled: 'canceled',
            started: 'started',
            success: 'success',
          },
        },
      },
    },
  },
});

function pipeline(): Pipeline {
  return {
    id: 1,
    number: 148,
    parent: 0,
    event: WebhookEvents.Push,
    event_reason: [],
    status: 'success',
    created: 1,
    updated: 2,
    started: 1,
    finished: 2,
    deploy_to: '',
    commit: '8af32d1',
    branch: 'main',
    message: 'Update infrastructure',
    timestamp: 1,
    ref: 'refs/heads/main',
    refspec: '',
    clone_url: '',
    title: '',
    sender: 'dev',
    author: 'dev',
    author_avatar: '',
    author_email: '',
    forge_url: '',
    reviewed_by: '',
    reviewed: 0,
    cancel_info: { canceled_by_user: '', canceled_by_step: '', superseded_by: 0 },
    version: 'dev',
    workflows: [
      {
        id: 1,
        pipeline_id: 1,
        pid: 1,
        name: 'ci',
        state: 'success',
        children: [
          {
            id: 1,
            uuid: 'a',
            pipeline_id: 1,
            pid: 1,
            ppid: 1,
            name: 'tofu validate',
            state: 'success',
            exit_code: 0,
            depends_on: [],
          },
          {
            id: 2,
            uuid: 'b',
            pipeline_id: 1,
            pid: 2,
            ppid: 1,
            name: 'tofu plan',
            state: 'success',
            exit_code: 0,
            depends_on: ['tofu validate'],
          },
        ],
      },
    ],
  };
}

describe('pipeline graph', () => {
  it('renders jobs from the pipeline and selects a step', async () => {
    const wrapper = shallowMount(PipelineGraph, {
      props: { pipeline: pipeline(), selectedStepId: null },
      global: { plugins: [i18n] },
    });

    expect(wrapper.text()).toContain('tofu validate');
    expect(wrapper.text()).toContain('Stage 1');
    expect(wrapper.text()).toContain('Stage 2');

    const plan = wrapper.findAll('button').find((button) => button.text().includes('tofu plan'));
    expect(plan).toBeDefined();
    await plan!.trigger('click');
    expect(wrapper.emitted('select')?.[0]).toEqual([2]);
  });

  it('highlights the edges that touch the selected step', () => {
    const wrapper = shallowMount(PipelineGraph, {
      props: { pipeline: pipeline(), selectedStepId: 2 },
      global: { plugins: [i18n] },
    });

    const active = wrapper.findAll('[data-edge-active="true"]');
    expect(active.length).toBeGreaterThan(0);
    expect(wrapper.find('[data-edge-active="false"]').exists()).toBe(false);
  });

  it('shows a timeline bar only for a step with recorded times', async () => {
    const value = pipeline();
    value.workflows![0].children![1].started = 100;
    value.workflows![0].children![1].finished = 140;
    const wrapper = shallowMount(PipelineGraph, {
      props: { pipeline: value, selectedStepId: null },
      global: { plugins: [i18n] },
    });

    const timelineButton = wrapper.findAll('button').find((button) => button.text() === 'Timeline');
    await timelineButton!.trigger('click');

    expect(wrapper.findAll('[data-timeline-bar]')).toHaveLength(1);
    expect(wrapper.text()).toContain('No recorded duration');
    wrapper.unmount();
  });
});
