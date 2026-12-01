export type ForgeType = 'github' | 'gitlab' | 'gitea' | 'bitbucket' | 'bitbucket-dc' | 'addon' | 'forgejo';

export interface Forge {
  id: number;
  type: ForgeType;
  name?: string;
  url: string;
  client?: string;
  oauth_client_secret?: string;
  skip_verify?: boolean;
  oauth_host?: string;
  orgs?: string[];
  additional_options?: Record<string, unknown>;
  access?: string;
  status?: string;
  last_error?: string;
  capabilities?: string[];
}

export interface ForgeDelivery {
  id: number;
  forge_id: number;
  repo_id: number;
  delivery: string;
  event: string;
  status: string;
  created: number;
}
