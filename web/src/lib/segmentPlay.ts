export interface SegmentInput {
  name: string;
  type: string;
  required?: boolean;
  options?: string[];
  default?: string;
}

export interface PipelineSegment {
  id: number;
  workflow: number;
  index: number;
  kind: string;
  state: string;
  blocking: boolean;
  optional: boolean;
  protected: boolean;
  reason?: string;
  attempt: number;
  message?: string;
  step_names?: string[];
  inputs?: SegmentInput[];
}

export type InputDraft = Record<string, string | boolean | string[]>;

export function canControl(segment: PipelineSegment, push: boolean, admin: boolean): boolean {
  if (segment.state !== 'waiting' || !push) {
    return false;
  }
  return !segment.protected || admin;
}

export function canSkip(segment: PipelineSegment, push: boolean, admin: boolean): boolean {
  return canControl(segment, push, admin) && segment.optional;
}

export function segmentTitle(segment: PipelineSegment): string {
  const names = (segment.step_names ?? []).filter((name) => name !== '');
  if (names.length > 0) {
    return names.join(', ');
  }
  return '';
}

export function initialDraft(inputs: SegmentInput[] | undefined): InputDraft {
  const draft: InputDraft = {};
  for (const input of inputs ?? []) {
    if (input.type === 'secret') {
      draft[input.name] = '';
      continue;
    }
    if (input.type === 'boolean') {
      draft[input.name] = input.default === 'true';
      continue;
    }
    if (input.type === 'multi-select') {
      draft[input.name] = (input.default ?? '')
        .split(',')
        .map((part) => part.trim())
        .filter((part) => part !== '');
      continue;
    }
    draft[input.name] = input.default ?? '';
  }
  return draft;
}

export function collectInputs(
  inputs: SegmentInput[] | undefined,
  draft: InputDraft,
): { ok: true; values: Record<string, string> } | { ok: false; name: string } {
  const values: Record<string, string> = {};
  for (const input of inputs ?? []) {
    const raw = draft[input.name];
    if (input.type === 'boolean') {
      values[input.name] = raw === true ? 'true' : 'false';
      continue;
    }
    if (input.type === 'multi-select') {
      const chosen = Array.isArray(raw) ? raw.filter((part) => part !== '') : [];
      if (input.required && chosen.length === 0) {
        return { ok: false, name: input.name };
      }
      if (chosen.length > 0) {
        values[input.name] = chosen.join(',');
      }
      continue;
    }
    const text = typeof raw === 'string' ? raw : '';
    if (text === '') {
      if (input.required) {
        return { ok: false, name: input.name };
      }
      continue;
    }
    if (input.type === 'integer' && !/^-?\d+$/.test(text)) {
      return { ok: false, name: input.name };
    }
    if (input.type === 'select' && input.options && !input.options.includes(text)) {
      return { ok: false, name: input.name };
    }
    values[input.name] = text;
  }
  return { ok: true, values };
}

export function samePayload(left: Record<string, string>, right: Record<string, string>): boolean {
  const keys = new Set([...Object.keys(left), ...Object.keys(right)]);
  for (const key of keys) {
    if ((left[key] ?? '') !== (right[key] ?? '')) {
      return false;
    }
  }
  return true;
}
