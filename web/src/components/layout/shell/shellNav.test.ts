import { describe, expect, it } from 'vitest';

import { shellNav } from './shellNav';

describe('shellNav', () => {
  it('shows nothing before sign-in', () => {
    expect(shellNav(undefined, true)).toEqual([]);
  });

  it('keeps a signed-in user in the workspace', () => {
    const ids = shellNav({ admin: false }, false).map((item) => item.id);
    expect(ids).toEqual(['overview', 'repositories', 'pipelines', 'secrets', 'settings']);
    expect(shellNav({ admin: false }, false).every((item) => item.section === 'workspace')).toBe(true);
  });

  it('puts runners and integrations in administration for an admin', () => {
    const items = shellNav({ admin: true }, false);
    expect(items.filter((item) => item.section === 'administration').map((item) => item.id)).toEqual([
      'agents',
      'forges',
      'queue',
      'features',
      'admin',
    ]);
    expect(items.find((item) => item.id === 'forges')?.to).toEqual({ name: 'admin-settings-forges' });
    expect(items.find((item) => item.id === 'agents')?.to).toEqual({ name: 'admin-settings-agents' });
  });

  it('hides the design preview until an administrator enables it', () => {
    const without = shellNav({ admin: true }, false).map((item) => item.id);
    const withPreview = shellNav({ admin: true }, false, true).map((item) => item.id);
    expect(without).not.toContain('preview');
    expect(withPreview).toContain('preview');
    expect(shellNav({ admin: false }, false, true).map((item) => item.id)).not.toContain('preview');
  });

  it('lets a non-admin open only their own runners', () => {
    const agents = shellNav({ admin: false }, true).find((item) => item.id === 'agents');
    expect(agents).toEqual({ id: 'agents', section: 'workspace', to: { name: 'user-agents' } });
  });
});
