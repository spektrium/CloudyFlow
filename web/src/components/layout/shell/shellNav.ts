export type ShellSection = 'workspace' | 'administration';

export interface ShellNavItem {
  id: string;
  section: ShellSection;
  to: { name: string };
}

export interface ShellUser {
  admin?: boolean;
}

// shellNav lists only pages that already have a route and data.
// Environments, artifacts and analytics stay out until their packages exist.
export function shellNav(
  user: ShellUser | undefined,
  userRegisteredAgents: boolean,
  designPreview = false,
): ShellNavItem[] {
  if (!user) {
    return [];
  }

  const items: ShellNavItem[] = [
    { id: 'overview', section: 'workspace', to: { name: 'home' } },
    { id: 'repositories', section: 'workspace', to: { name: 'repos' } },
    { id: 'pipelines', section: 'workspace', to: { name: 'pipelines' } },
    { id: 'secrets', section: 'workspace', to: { name: 'user-secrets' } },
    { id: 'settings', section: 'workspace', to: { name: 'user' } },
  ];

  if (!user.admin && userRegisteredAgents) {
    items.push({ id: 'agents', section: 'workspace', to: { name: 'user-agents' } });
  }

  if (user.admin) {
    items.push(
      { id: 'agents', section: 'administration', to: { name: 'admin-settings-agents' } },
      { id: 'forges', section: 'administration', to: { name: 'admin-settings-forges' } },
      { id: 'queue', section: 'administration', to: { name: 'admin-settings-queue' } },
      { id: 'features', section: 'administration', to: { name: 'admin-settings-features' } },
    );
    if (designPreview) {
      items.push({ id: 'preview', section: 'administration', to: { name: 'admin-preview' } });
    }
    items.push({ id: 'admin', section: 'administration', to: { name: 'admin-settings' } });
  }

  return items;
}
