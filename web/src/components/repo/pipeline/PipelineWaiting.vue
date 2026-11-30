<template>
  <section
    v-if="show"
    class="border-wp-background-400 bg-wp-background-100 rounded-lg border"
    aria-live="polite"
  >
    <header class="border-wp-background-400 border-b px-4 py-3">
      <h2 class="text-wp-text-100 text-sm font-medium">{{ $t('repo.pipeline.segments_title') }}</h2>
    </header>

    <p v-if="loading && segments === null" class="text-wp-text-alt-100 px-4 py-4 text-sm">
      {{ $t('repo.pipeline.segments_loading') }}
    </p>
    <div v-else-if="failed" class="flex flex-wrap items-center gap-3 px-4 py-4">
      <p class="text-wp-error-100 text-sm">{{ $t('repo.pipeline.segments_error') }}</p>
      <Button type="button" :text="$t('repo.pipeline.segments_retry')" @click="$emit('reload')" />
    </div>
    <ul v-else class="divide-wp-background-400 divide-y">
      <li v-for="segment in waiting" :key="segment.id" class="flex flex-wrap items-center gap-3 px-4 py-3">
        <div class="min-w-0 flex-1">
          <div class="text-wp-text-100 flex items-center gap-2 text-sm">
            <span class="truncate">{{ title(segment) }}</span>
            <span
              v-if="segment.protected"
              class="bg-wp-background-200 text-wp-text-alt-100 rounded px-1.5 py-0.5 text-xs"
            >
              {{ $t('repo.pipeline.segment_protected') }}
            </span>
          </div>
          <p v-if="segment.message" class="text-wp-text-alt-100 mt-1 text-sm">{{ segment.message }}</p>
        </div>
        <div v-if="control(segment)" class="flex gap-2">
          <Button
            color="green"
            :text="$t('repo.pipeline.segment_play')"
            :data-segment="segment.id"
            data-action="play"
            @click="open(segment)"
          />
          <Button
            v-if="skipAllowed(segment)"
            :text="$t('repo.pipeline.segment_skip')"
            :data-segment="segment.id"
            data-action="skip"
            :disabled="pending"
            :is-loading="pending && pendingAction === 'skip' && openId === segment.id"
            @click="runSkip(segment)"
          />
        </div>
      </li>
    </ul>

    <div
      v-if="opened"
      class="border-wp-background-400 border-t px-4 py-4"
      role="dialog"
      aria-modal="true"
      :aria-labelledby="dialogTitleId"
    >
      <h3 :id="dialogTitleId" class="text-wp-text-100 text-sm font-medium">{{ title(opened) }}</h3>
      <p v-if="opened.message" class="text-wp-text-100 mt-2 text-sm">{{ opened.message }}</p>
      <p class="text-wp-text-alt-100 mt-2 text-sm">
        {{ opened.kind === 'approval' ? $t('repo.pipeline.segment_approval') : $t('repo.pipeline.segment_manual') }}
      </p>

      <form class="mt-3 flex flex-col gap-3" @submit.prevent="confirm">
        <div v-for="input in opened.inputs ?? []" :key="input.name">
          <label class="text-wp-text-100 mb-1 block text-sm" :for="fieldId(input.name)">
            {{ input.name }}
            <span v-if="input.required" class="text-wp-text-alt-100">{{ $t('repo.pipeline.segment_required') }}</span>
          </label>
          <select
            v-if="input.type === 'select'"
            :id="fieldId(input.name)"
            v-model="draft[input.name]"
            class="border-wp-control-neutral-300 bg-wp-background-100 text-wp-text-100 w-full rounded-md border px-2 py-1"
          >
            <option v-if="!input.required" value="" />
            <option v-for="option in input.options ?? []" :key="option" :value="option">{{ option }}</option>
          </select>
          <div v-else-if="input.type === 'multi-select'" class="flex flex-col gap-1">
            <label v-for="option in input.options ?? []" :key="option" class="text-wp-text-100 flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                :checked="chosen(input.name, option)"
                @change="toggleOption(input.name, option)"
              />
              <span>{{ option }}</span>
            </label>
          </div>
          <label v-else-if="input.type === 'boolean'" class="text-wp-text-100 flex items-center gap-2 text-sm">
            <input :id="fieldId(input.name)" v-model="draft[input.name]" type="checkbox" />
            <span>{{ input.name }}</span>
          </label>
          <input
            v-else
            :id="fieldId(input.name)"
            v-model="draft[input.name]"
            class="border-wp-control-neutral-300 bg-wp-background-100 text-wp-text-100 w-full rounded-md border px-2 py-1"
            :type="input.type === 'secret' ? 'password' : 'text'"
            :inputmode="input.type === 'integer' ? 'numeric' : undefined"
            autocomplete="off"
          />
        </div>

        <p v-if="invalid" class="text-wp-error-100 text-sm">{{ $t('repo.pipeline.segment_invalid') }}</p>
        <p v-if="actionError" class="text-wp-error-100 text-sm">{{ actionError }}</p>

        <div class="flex gap-2">
          <Button
            color="green"
            type="submit"
            :text="$t('repo.pipeline.segment_confirm')"
            data-action="confirm"
            :disabled="pending"
            :is-loading="pending && pendingAction === 'play'"
          />
          <Button type="button" :text="$t('repo.pipeline.segment_close')" :disabled="pending" @click="close" />
        </div>
      </form>
    </div>
  </section>
</template>

<script lang="ts" setup>
import { computed, ref, useId, watch } from 'vue';
import { useI18n } from 'vue-i18n';

import Button from '~/components/atomic/Button.vue';
import {
  canControl,
  canSkip,
  collectInputs,
  initialDraft,
  samePayload,
  segmentTitle,
} from '~/lib/segmentPlay';
import type { InputDraft, PipelineSegment } from '~/lib/segmentPlay';

const props = defineProps<{
  segments: PipelineSegment[] | null;
  loading: boolean;
  failed: boolean;
  push: boolean;
  admin: boolean;
  play: (segment: PipelineSegment, inputs: Record<string, string>, key: string) => Promise<void>;
  skip: (segment: PipelineSegment, key: string) => Promise<void>;
}>();

defineEmits<{ reload: [] }>();

const i18n = useI18n();

const dialogTitleId = useId();
const openId = ref<number | null>(null);
const draft = ref<InputDraft>({});
const pending = ref(false);
const pendingAction = ref<'play' | 'skip' | null>(null);
const invalid = ref(false);
const actionError = ref('');
const idempotencyKey = ref('');
const sentAction = ref<'play' | 'skip' | null>(null);
const sentBody = ref<Record<string, string> | null>(null);

const waiting = computed(() => (props.segments ?? []).filter((segment) => segment.state === 'waiting'));
const opened = computed(() => waiting.value.find((segment) => segment.id === openId.value) ?? null);
const show = computed(() => (props.loading && props.segments === null) || props.failed || waiting.value.length > 0);

function title(segment: PipelineSegment): string {
  return segmentTitle(segment) || i18n.t('repo.pipeline.segment_step', { index: segment.index });
}

function control(segment: PipelineSegment): boolean {
  return canControl(segment, props.push, props.admin);
}

function skipAllowed(segment: PipelineSegment): boolean {
  return canSkip(segment, props.push, props.admin);
}

function fieldId(name: string): string {
  return `${dialogTitleId}-${name}`;
}

function open(segment: PipelineSegment): void {
  if (pending.value) {
    return;
  }
  openId.value = segment.id;
  draft.value = initialDraft(segment.inputs);
  invalid.value = false;
  actionError.value = '';
  idempotencyKey.value = '';
  sentBody.value = null;
  sentAction.value = null;
}

function close(): void {
  if (pending.value) {
    return;
  }
  openId.value = null;
  draft.value = {};
}

function chosen(name: string, option: string): boolean {
  const value = draft.value[name];
  return Array.isArray(value) && value.includes(option);
}

function toggleOption(name: string, option: string): void {
  const current = Array.isArray(draft.value[name]) ? [...(draft.value[name] as string[])] : [];
  const next = current.includes(option) ? current.filter((item) => item !== option) : [...current, option];
  draft.value = { ...draft.value, [name]: next };
}

function keyFor(action: 'play' | 'skip', body: Record<string, string>): string {
  if (
    idempotencyKey.value !== '' &&
    sentAction.value === action &&
    sentBody.value !== null &&
    samePayload(sentBody.value, body)
  ) {
    return idempotencyKey.value;
  }
  idempotencyKey.value = crypto.randomUUID();
  sentAction.value = action;
  sentBody.value = body;
  return idempotencyKey.value;
}

async function confirm(): Promise<void> {
  const segment = opened.value;
  if (segment === null || pending.value) {
    return;
  }
  const collected = collectInputs(segment.inputs, draft.value);
  if (!collected.ok) {
    invalid.value = true;
    return;
  }
  invalid.value = false;
  actionError.value = '';
  const key = keyFor('play', collected.values);
  pending.value = true;
  pendingAction.value = 'play';
  try {
    await props.play(segment, collected.values, key);
    for (const input of segment.inputs ?? []) {
      if (input.type === 'secret') {
        draft.value[input.name] = '';
      }
    }
    openId.value = null;
  } catch (error) {
    actionError.value = error instanceof Error ? error.message : '';
  } finally {
    pending.value = false;
    pendingAction.value = null;
  }
}

async function runSkip(segment: PipelineSegment): Promise<void> {
  if (pending.value) {
    return;
  }
  openId.value = segment.id;
  actionError.value = '';
  const key = keyFor('skip', {});
  pending.value = true;
  pendingAction.value = 'skip';
  try {
    await props.skip(segment, key);
    openId.value = null;
  } catch (error) {
    actionError.value = error instanceof Error ? error.message : '';
  } finally {
    pending.value = false;
    pendingAction.value = null;
  }
}

watch(
  () => props.segments,
  () => {
    if (opened.value === null) {
      openId.value = null;
    }
  },
);
</script>
