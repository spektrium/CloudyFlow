<template>
  <div class="flex h-full min-h-0 w-full">
    <aside
      class="border-wp-background-400 bg-wp-background-100 hidden shrink-0 flex-col border-r md:flex"
      :class="collapsed ? 'w-16' : 'w-60'"
    >
      <div class="text-wp-text-alt-100 px-4 pt-4 pb-2 text-xs font-medium tracking-wide uppercase">
        <span v-if="!collapsed">{{ $t('shell.workspace') }}</span>
      </div>
      <nav class="flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-2">
        <router-link
          v-for="item in items"
          :key="item.id"
          :to="item.to"
          :title="item.label"
          class="flex items-center gap-2 rounded-md px-2 py-2 text-sm"
          :class="
            isActive(item.id)
              ? 'bg-violet-100 text-violet-800 dark:bg-violet-950/50 dark:text-violet-100'
              : 'text-wp-text-100 hover:bg-wp-control-neutral-100'
          "
        >
          <Icon :name="item.icon" class="shrink-0" />
          <span v-if="!collapsed" class="truncate">{{ item.label }}</span>
        </router-link>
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
          <a class="hidden rounded-md px-2 py-1 text-sm hover:bg-white/10 sm:inline" href="https://woodpecker-ci.org/">
            {{ $t('docs') }}
          </a>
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
import { computed } from 'vue';
import { useI18n } from 'vue-i18n';
import type { RouteLocationRaw } from 'vue-router';
import { useRoute } from 'vue-router';

import Button from '~/components/atomic/Button.vue';
import Icon from '~/components/atomic/Icon.vue';
import type { IconNames } from '~/components/atomic/Icon.vue';
import useAuthentication from '~/compositions/useAuthentication';
import useConfig from '~/compositions/useConfig';
import useUserConfig from '~/compositions/useUserConfig';

import ActivePipelines from '../header/ActivePipelines.vue';

interface NavItem {
  id: string;
  label: string;
  icon: IconNames;
  to: RouteLocationRaw;
}

const { t } = useI18n();
const route = useRoute();
const config = useConfig();
const userConfig = useUserConfig();
const { user } = useAuthentication();
const collapsed = useStorage('cloudyflow:sidebar-collapsed', false);
const { enableSwagger, rootPath, userRegisteredAgents } = config;
const apiUrl = `${rootPath ?? ''}/swagger/index.html`;

const items = computed<NavItem[]>(() => {
  if (!user) {
    return [];
  }

  const entries: NavItem[] = [
    { id: 'overview', label: t('shell.overview'), icon: 'info', to: { name: 'home' } },
    { id: 'repositories', label: t('shell.repositories'), icon: 'repo', to: { name: 'repos' } },
    { id: 'pipelines', label: t('shell.pipelines'), icon: 'list-group', to: { name: 'pipelines' } },
    { id: 'secrets', label: t('shell.secrets'), icon: 'secret', to: { name: 'user-secrets' } },
  ];

  if (user.admin || userRegisteredAgents) {
    entries.push({
      id: 'agents',
      label: t('shell.agents'),
      icon: 'agent',
      to: { name: user.admin ? 'admin-settings-agents' : 'user-agents' },
    });
  }
  if (user.admin) {
    entries.push({ id: 'queue', label: t('shell.queue'), icon: 'tray-full', to: { name: 'admin-settings-queue' } });
    entries.push({ id: 'admin', label: t('shell.admin'), icon: 'settings', to: { name: 'admin-settings' } });
  }
  entries.push({ id: 'settings', label: t('shell.settings'), icon: 'settings-outline', to: { name: 'user' } });
  return entries;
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
  if (id === 'queue') {
    return name === 'admin-settings-queue';
  }
  if (id === 'admin') {
    return name.startsWith('admin-') && name !== 'admin-settings-agents' && name !== 'admin-settings-queue';
  }
  if (id === 'settings') {
    return name === 'user' || (name.startsWith('user-') && name !== 'user-secrets' && name !== 'user-agents');
  }
  return false;
}

function saveRedirect() {
  userConfig.setUserConfig('redirectUrl', route.fullPath);
}
</script>

<style scoped>
#scroll-component {
  scrollbar-gutter: stable;
}
</style>
