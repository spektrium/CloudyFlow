export interface Feature {
  key: string;
  status: string;
  enabled: boolean;
  toggleable: boolean;
}

export interface FeatureUse {
  mode: string;
}
