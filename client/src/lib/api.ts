import axios from "axios";
import { Project, ProjectListResponse } from "@/types/project";
import { JoinToken } from "@/types/node_type";
import { NodeOption, ProjectPath, ProjectScan } from "@/types/project_scan";
import { CommandOutput, CommandRun } from "@/types/command_run";
import { LogFiles } from "@/types/log";
import { BackupRun } from "@/types/backup";
import { CronJob, CronRun } from "@/types/cron";
import { NodeServices } from "@/types/service";
import { ApiToken, CreatedApiToken, NewApiToken } from "@/types/api-token";
import { McpCallFilter, McpCallPage } from "@/types/mcp-call";
import { DashboardUser, NewUser } from "@/types/user";
import { DestinationKind, NotificationDestination, NotificationList } from "@/types/notification";
import { Role } from "@/lib/roles";

const api = axios.create({
  baseURL: "/api/v1",
  headers: {
    "Content-Type": "application/json",
  },
  withCredentials: true,
});

api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (
      error.response?.status === 401 &&
      error.config?.url !== "/auth/login" &&
      window.location.pathname !== "/login"
    ) {
      window.location.assign("/login");
    }

    return Promise.reject(error);
  },
);

// Projects API. Projects themselves come from agents (`projects` messages);
// the dashboard can only point an agent at extra directories (projectScanApi).
export const projectsApi = {
  list: async (limit = 10, offset = 0) => {
    const response = await api.get<ProjectListResponse>("/projects", {
      params: { limit, offset },
    });
    return response.data;
  },

  get: async (id: string) => {
    const response = await api.get<Project>(`/projects/${id}`);
    return response.data;
  },

  delete: async (id: string) => {
    const response = await api.delete(`/projects/${id}`);
    return response.data;
  },

  listByNode: async (nodeId: number, limit = 10, offset = 0) => {
    const response = await api.get<ProjectListResponse>(
      `/nodes/${nodeId}/projects`,
      {
        params: { limit, offset },
      },
    );
    return response.data;
  },
};

// Agent enrollment
export const nodesApi = {
  // nodeId set = re-enroll that node instead of adding a new one
  createJoinToken: async (nodeId?: number) => {
    const response = await api.post<{ data: JoinToken }>(
      "/nodes/join-tokens",
      nodeId ? { node_id: nodeId } : {},
    );
    return response.data.data;
  },

  revokeKey: async (nodeId: number) => {
    const response = await api.delete(`/nodes/${nodeId}/key`);
    return response.data;
  },

  list: async () => {
    const response = await api.get<{ data: NodeOption[] }>("/nodes", {
      params: { limit: 200, page: 1, search: "" },
    });
    return response.data.data ?? [];
  },
};

// How each node searches for projects, plus project directories added by hand.
export const projectScanApi = {
  get: async (nodeId: number) => {
    const response = await api.get<{ data: ProjectScan }>(`/nodes/${nodeId}/project-settings`);
    return response.data.data;
  },

  update: async (nodeId: number, autoScan: boolean, scanInterval: number) => {
    const response = await api.put<{ data: ProjectScan }>(`/nodes/${nodeId}/project-settings`, {
      auto_scan: autoScan,
      scan_interval: scanInterval,
    });
    return response.data.data;
  },

  rescan: async (nodeId: number) => {
    await api.post(`/nodes/${nodeId}/rescan-projects`);
  },

  addPath: async (nodeId: number, path: string) => {
    const response = await api.post<{ data: ProjectPath }>(`/nodes/${nodeId}/project-paths`, { path });
    return response.data.data;
  },

  deletePath: async (nodeId: number, pathId: number) => {
    await api.delete(`/nodes/${nodeId}/project-paths/${pathId}`);
  },
};

// Project commands run by name on the project's node; see docs/PROTOCOL.md.
export const commandRunsApi = {
  start: async (projectId: string, command: string) => {
    const response = await api.post<{ data: CommandRun }>(`/projects/${projectId}/runs`, { command });
    return response.data.data;
  },

  list: async (projectId: string, limit = 20, offset = 0) => {
    const response = await api.get<{ data: CommandRun[] }>(`/projects/${projectId}/runs`, {
      params: { limit, offset },
    });
    return response.data.data ?? [];
  },

  get: async (runId: string) => {
    const response = await api.get<{ data: { run: CommandRun; output: CommandOutput[] } }>(`/runs/${runId}`);
    return response.data.data;
  },

  cancel: async (runId: string) => {
    await api.post(`/runs/${runId}/cancel`);
  },

  // Streams the run: the run, its output so far, live output, the final run.
  socketUrl: (runId: string) => {
    const protocol = window.location.protocol === "https:" ? "wss" : "ws";
    return `${protocol}://${window.location.host}/api/v1/runs/${runId}/ws`;
  },
};

// The files in a project's declared log folders, read by the node's agent as
// the config file's owner; see docs/PROTOCOL.md.
export const logsApi = {
  list: async (projectId: string) => {
    const response = await api.get<{ data: LogFiles }>(`/projects/${projectId}/logs`);
    return response.data.data;
  },

  // Streams up to maxBytes ending at before (the end of the file if
  // omitted), then, with follow, what is written after it.
  socketUrl: (projectId: string, file: string, opts: { before?: number; maxBytes?: number; follow?: boolean }) => {
    const protocol = window.location.protocol === "https:" ? "wss" : "ws";
    const params = new URLSearchParams({ file });
    if (opts.before !== undefined) params.set("before", String(opts.before));
    if (opts.maxBytes !== undefined) params.set("max_bytes", String(opts.maxBytes));
    if (opts.follow) params.set("follow", "true");
    return `${protocol}://${window.location.host}/api/v1/projects/${projectId}/logs/ws?${params}`;
  },
};

// A project's backups, made by the node's agent from what the project's
// config.vpspilot.json declares; see docs/PROTOCOL.md.
export const backupsApi = {
  list: async (projectId: string, limit = 20) => {
    const response = await api.get<{ data: BackupRun[] }>(`/projects/${projectId}/backups`, {
      params: { limit },
    });
    return response.data.data ?? [];
  },

  // Back up now. The run stays "running" until the agent reports.
  start: async (projectId: string) => {
    const response = await api.post<{ data: BackupRun }>(`/projects/${projectId}/backups`);
    return response.data.data;
  },
};

// A project's cron jobs, run by the node's agent; the hub only records them.
export const cronApi = {
  // Each job with its latest run.
  jobs: async (projectId: string) => {
    const response = await api.get<{ data: CronJob[] }>(`/projects/${projectId}/cron`);
    return response.data.data ?? [];
  },

  // One job's runs, newest first. The hub keeps the last 50.
  runs: async (projectId: string, command: string, limit = 20) => {
    const response = await api.get<{ data: CronRun[] }>(`/projects/${projectId}/cron/runs`, {
      params: { command, limit },
    });
    return response.data.data ?? [];
  },
};

// A node's systemd services, as its agent last reported them.
export const servicesApi = {
  list: async (nodeId: number) => {
    const response = await api.get<NodeServices>(`/nodes/${nodeId}/services`);
    return { ...response.data, data: response.data.data ?? [] };
  },

  // Starred services raise the node's "Starred services" alerts. Operator.
  star: async (nodeId: number, name: string, starred: boolean) => {
    await api.put(`/nodes/${nodeId}/services/${encodeURIComponent(name)}/star`, { starred });
  },
};

// Dashboard users. Admin only: the hub answers 403 to other roles.
export const usersApi = {
  list: async () => {
    const response = await api.get<{ data: DashboardUser[] }>("/users");
    return response.data.data ?? [];
  },

  create: async (user: NewUser) => {
    const response = await api.post<{ data: DashboardUser }>("/users", user);
    return response.data.data;
  },

  setRole: async (id: number, role: Role) => {
    const response = await api.put<{ data: DashboardUser }>(`/users/${id}/role`, { role });
    return response.data.data;
  },

  // Also ends every session the user has.
  resetPassword: async (id: number, password: string) => {
    await api.put(`/users/${id}/password`, { password });
  },

  remove: async (id: number) => {
    await api.delete(`/users/${id}`);
  },
};

// The hub's error message from a failed request, or `fallback`.
// Where alerts are sent. Admin only: webhook URLs carry secrets.
export const notificationsApi = {
  list: async () => {
    const response = await api.get<NotificationList>("/notifications");
    return { data: response.data.data ?? [], email_configured: response.data.email_configured };
  },

  create: async (kind: DestinationKind, target: string) => {
    const response = await api.post<{ data: NotificationDestination }>("/notifications", { kind, target });
    return response.data.data;
  },

  setEnabled: async (id: number, enabled: boolean) => {
    const response = await api.put<{ data: NotificationDestination }>(`/notifications/${id}`, { enabled });
    return response.data.data;
  },

  // Sends a test message; rejects with the reason when it isn't delivered.
  test: async (id: number) => {
    await api.post(`/notifications/${id}/test`);
  },

  remove: async (id: number) => {
    await api.delete(`/notifications/${id}`);
  },
};

// The signed-in user's own API tokens, for MCP clients. Any role.
export const apiTokensApi = {
  list: async () => {
    const response = await api.get<{ data: ApiToken[] | null }>("/tokens");
    return response.data.data ?? [];
  },

  create: async (token: NewApiToken) => {
    const response = await api.post<{ data: CreatedApiToken }>("/tokens", token);
    return response.data.data;
  },

  remove: async (id: number) => {
    await api.delete(`/tokens/${id}`);
  },
};

// The audit log of MCP tool calls, newest first. Admin only. `before` is the
// previous page's `next`.
export const mcpCallsApi = {
  list: async (filter: McpCallFilter, before?: number) => {
    const response = await api.get<McpCallPage>("/mcp-calls", { params: { ...filter, before } });
    return response.data;
  },
};

export function apiErrorMessage(err: unknown, fallback: string): string {
  if (axios.isAxiosError(err) && typeof err.response?.data?.error === "string") {
    return err.response.data.error;
  }
  return fallback;
}

export default api;
