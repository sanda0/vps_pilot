// The hub serves MCP next to the dashboard, on the same address.
export const mcpUrl = () => `${window.location.origin}/mcp`;

// The Claude Desktop extension of the latest release (extension/).
export const EXTENSION_URL = "https://github.com/sanda0/vps_pilot/releases/latest/download/vps-pilot.mcpb";

// Custom connectors are called from Anthropic's servers, which only reach
// public addresses, over HTTPS on port 443. A private domain can't be told
// from here.
export function claudeWebCanReach(url: string): boolean {
  const { protocol, hostname, port } = new URL(url);
  return protocol === "https:" && port === "" && hostname.includes(".") && !/^[\d.]+$/.test(hostname);
}

// User scope: without it, Claude Code connects only in the current folder.
export function claudeCodeCommand(url: string, token: string): string {
  return `claude mcp add --scope user --transport http vps-pilot ${url} \\\n  --header "Authorization: Bearer ${token}"`;
}

// Claude Desktop reaches the hub through the mcp-remote bridge, which refuses
// plain HTTP to other machines unless told otherwise. The header has no space
// and takes its value from env because some clients split args on spaces.
export function claudeDesktopConfig(url: string, token: string): string {
  const { protocol, hostname } = new URL(url);
  const local = ["localhost", "127.0.0.1", "[::1]"].includes(hostname);
  const args = ["-y", "mcp-remote", url, "--header", "Authorization:${AUTH_HEADER}"];
  if (protocol === "http:" && !local) args.push("--allow-http");
  const server = { command: "npx", args, env: { AUTH_HEADER: `Bearer ${token}` } };
  return JSON.stringify({ mcpServers: { "vps-pilot": server } }, null, 2);
}
