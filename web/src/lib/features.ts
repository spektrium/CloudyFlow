export interface FeatureRow {
  key: string;
  status: string;
  enabled: boolean;
  toggleable: boolean;
}

export const previewSections = ['environments', 'artifacts', 'analytics'] as const;

export type PreviewSection = (typeof previewSections)[number];

// previewAllowed is true only after the server accepted the direct URL.
// A hidden menu item is not enough: a disabled feature stays off here too.
export function previewAllowed(status: number, mode: string | null): boolean {
  return status === 200 && mode === 'fixture';
}

export function featureName(translate: (key: string) => string, key: string): string {
  switch (key) {
    case 'design_preview':
      return translate('feature_name.design_preview');
    case 'environments':
      return translate('feature_name.environments');
    case 'artifacts':
      return translate('feature_name.artifacts');
    case 'analytics':
      return translate('feature_name.analytics');
    case 'local_login':
      return translate('feature_name.local_login');
    case 'forge_connections':
      return translate('feature_name.forge_connections');
    case 'runner_enrollment':
      return translate('feature_name.runner_enrollment');
    default:
      return translate('feature_name.unknown');
  }
}

export function featureStatus(translate: (key: string) => string, status: string): string {
  switch (status) {
    case 'planned':
      return translate('feature_status.planned');
    case 'experimental':
      return translate('feature_status.experimental');
    case 'stable':
      return translate('feature_status.stable');
    default:
      return translate('feature_status.unknown');
  }
}
