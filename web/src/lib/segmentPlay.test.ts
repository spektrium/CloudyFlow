import { describe, expect, it } from 'vitest';

import { canControl, canSkip, collectInputs, initialDraft, samePayload, segmentTitle } from './segmentPlay';
import type { PipelineSegment } from './segmentPlay';

function waiting(extra: Partial<PipelineSegment> = {}): PipelineSegment {
  return {
    id: 1,
    workflow: 1,
    index: 1,
    kind: 'approval',
    state: 'waiting',
    blocking: true,
    optional: false,
    protected: false,
    attempt: 0,
    step_names: ['approve'],
    ...extra,
  };
}

describe('segment play rules', () => {
  it('offers play only while the segment is waiting and the user may push', () => {
    expect(canControl(waiting(), true, false)).toBe(true);
    expect(canControl(waiting({ state: 'queued' }), true, false)).toBe(false);
    expect(canControl(waiting(), false, true)).toBe(false);
    expect(canControl(waiting({ protected: true }), true, false)).toBe(false);
    expect(canControl(waiting({ protected: true }), true, true)).toBe(true);
  });

  it('offers skip only for an optional waiting segment', () => {
    expect(canSkip(waiting(), true, false)).toBe(false);
    expect(canSkip(waiting({ optional: true }), true, false)).toBe(true);
  });

  it('names the segment from its steps and does not keep a secret default', () => {
    expect(segmentTitle(waiting())).toBe('approve');
    const draft = initialDraft([
      { name: 'environment', type: 'select', default: 'staging', options: ['staging', 'prod'] },
      { name: 'token', type: 'secret', required: true, default: 'hidden' },
    ]);
    expect(draft.environment).toBe('staging');
    expect(draft.token).toBe('');
  });

  it('rejects a missing required value and keeps a secret out of an empty payload', () => {
    const inputs = [
      { name: 'environment', type: 'select', required: true, options: ['staging'] },
      { name: 'token', type: 'secret', required: true },
    ];
    expect(collectInputs(inputs, { environment: '', token: '' }).ok).toBe(false);
    const collected = collectInputs(inputs, { environment: 'staging', token: 's3cr3t' });
    expect(collected).toEqual({ ok: true, values: { environment: 'staging', token: 's3cr3t' } });
  });

  it('treats the same input map as one request body', () => {
    expect(samePayload({ environment: 'staging' }, { environment: 'staging' })).toBe(true);
    expect(samePayload({ environment: 'staging' }, { environment: 'prod' })).toBe(false);
  });
});
