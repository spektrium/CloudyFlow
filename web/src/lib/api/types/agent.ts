export interface Agent {
  id: number;
  name: string;
  owner_id: number;
  org_id: number;
  created: number;
  updated: number;
  last_contact: number;
  platform: string;
  backend: string;
  capacity: number;
  version: string;
  no_schedule: boolean;
  custom_labels: Record<string, string>;
  filters: Record<string, string>;
  state?: string;
  repo_id?: number;
  enrollment?: string;
  command?: string;
  note?: string;
}
