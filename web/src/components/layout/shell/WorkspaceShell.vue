<template>
  <div class="flex h-full min-h-0 w-full">
    <aside
      class="border-wp-background-400 bg-wp-background-100 hidden shrink-0 flex-col border-r md:flex"
      :class="collapsed ? 'w-16' : 'w-60'"
    >
      <nav class="font-shell flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-shell">
        <template v-for="section in sections" :key="section.id">
          <div class="text-wp-text-alt-100 px-shell pt-4 pb-2 text-xs font-medium tracking-wide uppercase">
            <span v-if="!collapsed">{{ section.label }}</span>
          </div>
          <router-link
            v-for="item in section.items"
            :key="item.id"
            :to="item.to"
            :title="item.label"
            class="flex items-center gap-2 rounded-md px-shell py-2 text-shell"
            :class="
              isActive(item.id)
                ? 'bg-wp-nav-active text-wp-nav-active-text'
                : 'text-wp-text-100 hover:bg-wp-control-neutral-100'
            "
          >
            <Icon :name="item.icon" class="shrink-0" />
            <span v-if="!collapsed" class="truncate">{{ item.label }}</span>
          </router-link>
        </template>
      </nav>
      <button
        type="button"
        class="text-wp-text-alt-100 hover:bg-wp-control-neutral-100 m-2 rounded-md px-2 py-2 text-left text-sm"
        @click="collapsed = !collapsed"
      >
        {{ collapsed ? $t('shell.expand') : $t('shell.collapse') }}
      </button>
    </aside>

    <div class="flex min-w-0 flex-1 flex-col">
      <header class="bg-wp-primary-200 text-wp-primary-text-100 flex h-14 shrink-0 items-center gap-4 px-4">
        <router-link :to="{ name: 'home' }" class="flex items-center gap-2 font-semibold">
          <svg viewBox="0 0 24 24" class="h-6 w-6" aria-hidden="true">
            <path fill="currentColor" d="M12 2 22 12 12 22 2 12Z" />
          </svg>
          <span>{{ $t('shell.product') }}</span>
        </router-link>
        <div class="ml-auto flex items-center gap-2">
          <ThemeSwitch />
          <a
            v-if="enableSwagger"
            class="hidden rounded-md px-2 py-1 text-sm hover:bg-white/10 sm:inline"
            :href="apiUrl"
          >
            {{ $t('api') }}
          </a>
          <ActivePipelines v-if="user" />
          <router-link v-if="user" :to="{ name: 'user' }" :title="$t('shell.settings')" class="flex items-center">
            <img v-if="user.avatar_url" :src="user.avatar_url" alt="" class="h-8 w-8 rounded-full" />
          </router-link>
          <Button
            v-else
            :text="$t('login')"
            :to="{ name: 'login' }"
            class="!text-wp-primary-text-100 !border-transparent !bg-white/10"
            @click="saveRedirect"
          />
        </div>
      </header>
      <div id="scroll-component" class="bg-wp-background-200 min-h-0 flex-1 overflow-y-auto">
        <slot />
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useStorage } from '@vueuse/core';
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import type { RouteLocationRaw } from 'vue-router';
import { useRoute } from 'vue-router';

import Button from '~/components/atomic/Button.vue';
import Icon from '~/components/atomic/Icon.vue';
import type { IconNames } from '~/components/atomic/Icon.vue';
import useApiClient from '~/compositions/useApiClient';
import useAuthentication from '~/compositions/useAuthentication';
import useConfig from '~/compositions/useConfig';
import useUserConfig from '~/compositions/useUserConfig';

import ActivePipelines from '../header/ActivePipelines.vue';
import { shellNav } from './shellNav';
import ThemeSwitch from './ThemeSwitch.vue';

interface NavItem {
  id: string;
  section: 'workspace' | 'administration';
  label: string;
  icon: IconNames;
  to: RouteLocationRaw;
}

const { t } = useI18n();
const route = useRoute();
const config = useConfig();
const userConfig = useUserConfig();
const { user } = useAuthentication();
const apiClient = useApiClient();
const designPreview = ref(false);
const collapsed = useStorage('cloudyflow:sidebar-collapsed', false);
const { enableSwagger, rootPath, userRegisteredAgents } = config;
const apiUrl = `${rootPath ?? ''}/swagger/index.html`;

const icons: Record<string, IconNames> = {
  overview: 'info',
  repositories: 'repo',
  pipelines: 'list-group',
  secrets: 'secret',
  settings: 'settings-outline',
  agents: 'agent',
  forges: 'forge',
  queue: 'tray-full',
  features: 'puzzle',
  preview: 'info',
  admin: 'settings',
};

function shellLabel(id: string): string {
  switch (id) {
    case 'overview':
      return t('shell.overview');
    case 'repositories':
      return t('shell.repositories');
    case 'pipelines':
      return t('shell.pipelines');
    case 'secrets':
      return t('shell.secrets');
    case 'settings':
      return t('shell.settings');
    case 'agents':
      return t('shell.runners');
    case 'forges':
      return t('shell.integrations');
    case 'queue':
      return t('shell.queue');
    case 'features':
      return t('shell.features');
    case 'preview':
      return t('shell.preview');
    case 'admin':
      return t('shell.admin');
    default:
      return t('shell.product');
  }
}

const items = computed<NavItem[]>(() =>
  shellNav(user ?? undefined, userRegisteredAgents, designPreview.value).map((item) => ({
    id: item.id,
    section: item.section,
    label: shellLabel(item.id),
    icon: icons[item.id],
    to: item.to,
  })),
);

const sections = computed(() => {
  const groups: { id: 'workspace' | 'administration'; label: string; items: NavItem[] }[] = [
    { id: 'workspace', label: t('shell.workspace'), items: [] },
    { id: 'administration', label: t('shell.administration'), items: [] },
  ];
  for (const item of items.value) {
    groups.find((group) => group.id === item.section)?.items.push(item);
  }
  return groups.filter((group) => group.items.length > 0);
});

function isActive(id: string) {
  const name = String(route.name ?? '');
  if (id === 'overview') {
    return name === 'home';
  }
  if (id === 'repositories') {
    return (
      name === 'repos' ||
      name === 'repo' ||
      name === 'repo-add' ||
      name === 'repo-manual' ||
      name.startsWith('repo-branch') ||
      name.startsWith('repo-pull') ||
      name.startsWith('repo-settings')
    );
  }
  if (id === 'pipelines') {
    return name === 'pipelines' || name.startsWith('repo-pipeline');
  }
  if (id === 'secrets') {
    return name === 'user-secrets';
  }
  if (id === 'agents') {
    return name === 'user-agents' || name === 'admin-settings-agents';
  }
  if (id === 'forges') {
    return name.startsWith('admin-settings-forges');
  }
  if (id === 'queue') {
    return name === 'admin-settings-queue';
  }
  if (id === 'features') {
    return name === 'admin-settings-features';
  }
  if (id === 'preview') {
    return name === 'admin-preview';
  }
  if (id === 'admin') {
    return (
      name.startsWith('admin-') &&
      name !== 'admin-settings-agents' &&
      name !== 'admin-settings-queue' &&
      name !== 'admin-settings-features' &&
      name !== 'admin-preview' &&
      !name.startsWith('admin-settings-forges')
    );
  }
  if (id === 'settings') {
    return name === 'user' || (name.startsWith('user-') && name !== 'user-secrets' && name !== 'user-agents');
  }
  return false;
}

function saveRedirect() {
  userConfig.setUserConfig('redirectUrl', route.fullPath);
}

onMounted(async () => {
  if (!user?.admin) {
    return;
  }
  try {
    const features = await apiClient.getFeatures();
    designPreview.value = (features ?? []).some((feature) => feature.key === 'design_preview' && feature.enabled);
  } catch {
    designPreview.value = false;
  }
});
</script>

<style scoped>
#scroll-component {
  scrollbar-gutter: stable;
}
</style>
