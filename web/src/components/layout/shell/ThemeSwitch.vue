<template>
  <label class="inline-flex items-center gap-2 text-sm">
    <span class="sr-only">{{ $t('user.settings.general.theme.theme') }}</span>
    <select
      class="border-wp-background-400 bg-wp-background-100 text-wp-text-100 rounded-md border px-2 py-1"
      :value="storeTheme"
      @change="onChange"
    >
      <option value="auto">{{ $t('user.settings.general.theme.auto') }}</option>
      <option value="light">{{ $t('user.settings.general.theme.light') }}</option>
      <option value="dark">{{ $t('user.settings.general.theme.dark') }}</option>
    </select>
  </label>
</template>

<script lang="ts" setup>
import { useTheme } from '~/compositions/useTheme';

const { storeTheme } = useTheme();

function onChange(event: Event) {
  const value = (event.target as HTMLSelectElement).value;
  if (value === 'light' || value === 'dark' || value === 'auto') {
    storeTheme.value = value;
  }
}
</script>
