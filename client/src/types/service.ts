// A node's systemd services (GET /nodes/:id/services), as its agent last
// reported them. Read-only: the dashboard can only star one.
export interface NodeService {
  name: string; // e.g. nginx.service
  description: string;
  load_state: string;
  active_state: string; // active, inactive, failed, activating, deactivating, …
  sub_state: string; // running, exited, dead, auto-restart, …
  since: number | null; // Unix seconds when active_state last changed
  restarts: number; // automatic restarts by systemd
  memory: number | null; // bytes
  cpu_percent: number | null; // of one core
  starred: boolean;
  present: boolean; // false: starred, but missing from the latest snapshot
  updated_at: number; // Unix seconds
}

export interface NodeServices {
  data: NodeService[];
  online: boolean;
  // Whether the connected agent reports services; null while offline.
  supported: boolean | null;
}
