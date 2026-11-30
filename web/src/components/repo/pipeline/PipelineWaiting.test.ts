import { flushPromises, mount } from '@vue/test-utils';
import { describe, expect, it, vi } from 'vitest';
import { createI18n } from 'vue-i18n';

import PipelineWaiting from '~/components/repo/pipeline/PipelineWaiting.vue';
import type { PipelineSegment } from '~/lib/segmentPlay';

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
          segments_title: 'Waiting steps',
          segments_loading: 'Loading waiting steps',
          segments_error: 'Waiting steps could not be loaded.',
          segments_retry: 'Try again',
          segment_play: 'Play',
          segment_skip: 'Skip',
          segment_protected: 'Protected',
          segment_approval: 'This confirms the step. No container is started.',
          segment_manual: 'The step is queued after you confirm.',
          segment_close: 'Close',
          segment_confirm: 'Confirm',
          segment_invalid: 'Check the values and try again.',
          segment_step: 'Step {index}',
          segment_required: 'Required',
        },
      },
    },
  },
});

function segment(extra: Partial<PipelineSegment> = {}): PipelineSegment {
  return {
    id: 4,
    workflow: 1,
    index: 1,
    kind: 'approval',
    state: 'waiting',
    blocking: true,
    optional: false,
    protected: false,
    attempt: 0,
    message: 'Применить план?',
    step_names: ['approve'],
    inputs: [
      { name: 'environment', type: 'select', required: true, options: ['staging', 'prod'] },
      { name: 'token', type: 'secret', required: true },
    ],
    ...extra,
  };
}

function mountPanel(props: Partial<InstanceType<typeof PipelineWaiting>['$props']> = {}) {
  return mount(PipelineWaiting, {
    props: {
      segments: [segment()],
      loading: false,
      failed: false,
      push: true,
      admin: false,
      play: vi.fn<() => Promise<void>>().mockResolvedValue(undefined),
      skip: vi.fn<() => Promise<void>>().mockResolvedValue(undefined),
      ...props,
    },
    global: { plugins: [i18n] },
  });
}

describe('pipeline waiting', () => {
  it('hides the panel when nothing is waiting', () => {
    const wrapper = mountPanel({ segments: [segment({ state: 'success' })] });
    expect(wrapper.text()).not.toContain('Waiting steps');
  });

  it('shows loading and an error with a retry', async () => {
    const loading = mountPanel({ segments: null, loading: true });
    expect(loading.text()).toContain('Loading waiting steps');

    const failed = mountPanel({ segments: null, loading: false, failed: true });
    expect(failed.text()).toContain('Waiting steps could not be loaded.');
    await failed.get('button').trigger('click');
    expect(failed.emitted('reload')).toHaveLength(1);
  });

  it('plays an approval once and does not promise a container', async () => {
    let release: () => void = () => undefined;
    const play = vi.fn<(segment: PipelineSegment, inputs: Record<string, string>, key: string) => Promise<void>>(
      async () =>
        new Promise<void>((resolve) => {
          release = resolve;
        }),
    );
    const wrapper = mountPanel({ play });
    expect(wrapper.text()).toContain('Применить план?');
    expect(wrapper.find('[data-action="skip"]').exists()).toBe(false);

    await wrapper.get('[data-action="play"]').trigger('click');
    expect(wrapper.text()).toContain('No container is started.');
    const secret = wrapper.get('input[type="password"]');
    expect(secret.attributes('autocomplete')).toBe('off');
    await wrapper.get('select').setValue('staging');
    await secret.setValue('s3cr3t-token');

    const confirm = wrapper.get('form');
    const submitted = confirm.trigger('submit');
    await flushPromises();
    expect(play).toHaveBeenCalledTimes(1);
    await wrapper.get('[data-action="confirm"]').trigger('click');
    expect(play).toHaveBeenCalledTimes(1);
    const [played, inputs, key] = play.mock.calls[0];
    expect(played.id).toBe(4);
    expect(inputs).toEqual({ environment: 'staging', token: 's3cr3t-token' });
    expect(key).toEqual(expect.any(String));

    release();
    await submitted;
    await flushPromises();
    expect(wrapper.find('input[type="password"]').exists()).toBe(false);
    expect(wrapper.text()).not.toContain('s3cr3t-token');
  });

  it('reuses the idempotency key when the same play is retried', async () => {
    const play = vi
      .fn<(segment: PipelineSegment, inputs: Record<string, string>, key: string) => Promise<void>>()
      .mockRejectedValueOnce(new Error('network'))
      .mockResolvedValueOnce(undefined);
    const wrapper = mountPanel({ play });
    await wrapper.get('[data-action="play"]').trigger('click');
    await wrapper.get('select').setValue('staging');
    await wrapper.get('input[type="password"]').setValue('s3cr3t-token');
    await wrapper.get('form').trigger('submit');
    await flushPromises();
    await wrapper.get('form').trigger('submit');
    await flushPromises();
    expect(play).toHaveBeenCalledTimes(2);
    expect(play.mock.calls[0][2]).toBe(play.mock.calls[1][2]);
  });

  it('shows skip only for an optional segment and hides play without permission', async () => {
    const optional = mountPanel({ segments: [segment({ kind: 'manual', optional: true, inputs: [] })] });
    expect(optional.find('[data-action="skip"]').exists()).toBe(true);
    await optional.get('[data-action="play"]').trigger('click');
    expect(optional.text()).toContain('The step is queued after you confirm.');
    expect(optional.text()).not.toContain('No container is started.');

    const denied = mountPanel({ push: false });
    expect(denied.find('[data-action="play"]').exists()).toBe(false);
    const protectedSegment = mountPanel({ segments: [segment({ protected: true })] });
    expect(protectedSegment.find('[data-action="play"]').exists()).toBe(false);
  });
});
