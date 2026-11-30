import { useColorMode } from '@vueuse/core';
import { watch } from 'vue';

const {
  store: storeTheme,
  state: resolvedTheme,
  system: systemTheme,
} = useColorMode({
  storageKey: 'woodpecker:theme',
});

function updateTheme() {
  if (resolvedTheme.value === 'dark') {
    document.documentElement.classList.remove('light');
    document.documentElement.classList.add('dark');
    document.documentElement.setAttribute('data-theme', 'dark');
    document.querySelector('meta[name=theme-color]')?.setAttribute('content', '#4c1d95');
  } else {
    document.documentElement.classList.remove('dark');
    document.documentElement.classList.add('light');
    document.documentElement.setAttribute('data-theme', 'light');
    document.querySelector('meta[name=theme-color]')?.setAttribute('content', '#5b21b6');
  }
}

watch([storeTheme, systemTheme], updateTheme, { immediate: true });

export function useTheme() {
  return {
    theme: resolvedTheme,
    storeTheme,
  };
}
