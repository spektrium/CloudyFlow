import { ref } from 'vue';

import useConfig from './useConfig';

const version = ref<{
  latest: string | undefined;
  current: string;
  currentShort: string;
  needsUpdate: boolean;
  usesNext: boolean;
}>();

const isInitialized = ref(false);

// CloudyFlow does not compare itself with Woodpecker releases.
export function useVersion() {
  if (isInitialized.value && version.value) {
    return version;
  }
  isInitialized.value = true;

  const config = useConfig();
  const current = config.version as string;
  const usesNext = current.startsWith('next');

  version.value = {
    latest: undefined,
    current,
    currentShort: usesNext ? 'next' : current,
    needsUpdate: false,
    usesNext,
  };

  return version;
}
