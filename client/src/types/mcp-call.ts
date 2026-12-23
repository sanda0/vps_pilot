export type McpResult = "ok" | "refused" | "error";

// One MCP tool call, from the hub's admin-only audit log.
export interface McpCall {
  id: number;
  username: string;
  token_name: string;
  tool: string;
  arguments: string; // JSON, but cut short if it was long
  result: McpResult; // refused: the token's role doesn't allow the tool
  error: string;
  duration_ms: number;
  created_at: number; // unix seconds
}

export interface McpCallPage {
  data: McpCall[];
  next: number | null; // `before` for the next, older page; null on the last
}

// Exact matches; an empty field matches everything.
export interface McpCallFilter {
  username: string;
  tool: string;
  result: McpResult | "";
}

export const NO_FILTER: McpCallFilter = { username: "", tool: "", result: "" };
