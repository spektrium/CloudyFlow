import { describe, expect, it } from 'vitest';

import { previewAllowed, previewSections } from './features';

describe('previewAllowed', () => {
  it('opens only the fixture mode from a successful response', () => {
    expect(previewAllowed(200, 'fixture')).toBe(true);
  });

  it('stays closed when the server rejects the direct URL', () => {
    expect(previewAllowed(403, 'fixture')).toBe(false);
    expect(previewAllowed(200, 'live')).toBe(false);
    expect(previewAllowed(200, null)).toBe(false);
  });

  it('lists future sections without counts', () => {
    expect(previewSections).toEqual(['environments', 'artifacts', 'analytics']);
    expect(JSON.stringify(previewSections)).not.toMatch(/\d/);
  });
});
