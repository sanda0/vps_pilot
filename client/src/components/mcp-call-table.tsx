import { useState } from "react";
import { Badge } from "@/components/ui/badge";
import { cn, formatDuration } from "@/lib/utils";
import { McpCall, McpResult } from "@/types/mcp-call";

const RESULT: Record<McpResult, { label: string; variant: "outline" | "secondary" | "destructive" }> = {
  ok: { label: "OK", variant: "outline" },
  refused: { label: "Refused", variant: "secondary" },
  error: { label: "Error", variant: "destructive" },
};

// The arguments and any error, two lines each until clicked.
function Details({ call }: { call: McpCall }) {
  const [open, setOpen] = useState(false);
  const clamp = open ? "" : "line-clamp-2";
  const args = call.arguments === "{}" ? "" : call.arguments;
  if (!args && !call.error) return <span className="text-muted-foreground">—</span>;
  return (
    <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="block w-full text-left text-xs">
      {args && <span className={cn("font-mono break-all", clamp)}>{args}</span>}
      {call.error && <span className={cn("break-words text-destructive", clamp)}>{call.error}</span>}
    </button>
  );
}

// Audit log entries, in the order given.
export function McpCallTable({ calls }: { calls: McpCall[] }) {
  return (
    <div className="rounded-lg border overflow-x-auto">
      <table className="w-full text-sm">
        <thead className="bg-muted/50 text-left text-muted-foreground">
          <tr>
            <th className="px-4 py-2 font-medium">Time</th>
            <th className="px-4 py-2 font-medium">User</th>
            <th className="px-4 py-2 font-medium">Tool</th>
            <th className="px-4 py-2 font-medium">Result</th>
            <th className="px-4 py-2 font-medium">Details</th>
            <th className="px-4 py-2 font-medium text-right">Took</th>
          </tr>
        </thead>
        <tbody>
          {calls.map((c) => (
            <tr key={c.id} className="border-t align-top">
              <td className="px-4 py-2 whitespace-nowrap text-muted-foreground">
                {new Date(c.created_at * 1000).toLocaleString()}
              </td>
              <td className="min-w-32 px-4 py-2 break-words">
                <div className="font-medium">{c.username}</div>
                <div className="text-xs text-muted-foreground">{c.token_name}</div>
              </td>
              <td className="min-w-40 max-w-64 px-4 py-2 font-mono text-xs break-all">{c.tool}</td>
              <td className="px-4 py-2">
                <Badge variant={RESULT[c.result].variant}>{RESULT[c.result].label}</Badge>
              </td>
              <td className="min-w-64 max-w-md px-4 py-2">
                <Details call={c} />
              </td>
              <td className="px-4 py-2 text-right whitespace-nowrap text-muted-foreground">
                {formatDuration(c.duration_ms)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
