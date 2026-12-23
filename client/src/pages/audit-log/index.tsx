import { useCallback, useEffect, useRef, useState } from "react";
import { useAtomValue } from "jotai";
import { Loader2, RefreshCw } from "lucide-react";
import { userAtom } from "@/atoms/user";
import { McpCallFilters } from "@/components/mcp-call-filters";
import { McpCallTable } from "@/components/mcp-call-table";
import { apiErrorMessage, mcpCallsApi } from "@/lib/api";
import { roleAllows } from "@/lib/roles";
import { McpCall, McpCallFilter, NO_FILTER } from "@/types/mcp-call";
import { Button } from "@/components/ui/button";
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from "@/components/ui/breadcrumb";

// `seen` plus `names`, sorted. Suggestions only ever grow, so
// filtering by one user doesn't hide the others.
const merge = (seen: string[], names: string[]) => [...new Set([...seen, ...names])].sort();

export default function AuditLogPage() {
  const me = useAtomValue(userAtom);
  const isAdmin = roleAllows(me?.role, "admin");
  const [filter, setFilter] = useState(NO_FILTER);
  const [calls, setCalls] = useState<McpCall[]>([]);
  const [usernames, setUsernames] = useState<string[]>([]);
  const [tools, setTools] = useState<string[]>([]);
  const [next, setNext] = useState<number | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  // Only the latest request may change the page, so a slow answer for an old
  // filter can't replace a newer one.
  const latest = useRef(0);

  // Loads the newest calls, or with `before` adds the page of older ones.
  const load = useCallback(
    async (before?: number) => {
      const request = ++latest.current;
      setLoading(true);
      setError(null);
      try {
        const page = await mcpCallsApi.list(filter, before);
        if (request !== latest.current) return;
        setCalls((list) => (before ? [...list, ...page.data] : page.data));
        setNext(page.next);
        setUsernames((seen) => merge(seen, page.data.map((c) => c.username)));
        setTools((seen) => merge(seen, page.data.map((c) => c.tool)));
      } catch (err) {
        if (request === latest.current) setError(apiErrorMessage(err, "Failed to load the audit log"));
      } finally {
        if (request === latest.current) setLoading(false);
      }
    },
    [filter],
  );

  useEffect(() => {
    if (isAdmin) load();
  }, [isAdmin, load]);

  // Drops the old filter's calls, so they never show under the new one.
  const changeFilter = (f: McpCallFilter) => {
    setCalls([]);
    setNext(null);
    setFilter(f);
  };

  return (
    <div className="flex-1 space-y-6 p-8">
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink href="/">Home</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Audit log</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">Audit log</h1>
          <p className="text-muted-foreground max-w-2xl">
            Every tool call AI assistants made over MCP with a valid token, including refused and failed ones. Tool
            output isn't stored. Entries are kept for 90 days.
          </p>
        </div>
        {isAdmin && (
          <Button variant="outline" onClick={() => load()} disabled={loading}>
            <RefreshCw className="h-4 w-4" />
            Refresh
          </Button>
        )}
      </div>

      {!isAdmin ? (
        <p className="text-muted-foreground">Only admins can read the audit log.</p>
      ) : (
        <>
          <McpCallFilters filter={filter} usernames={usernames} tools={tools} onChange={changeFilter} />
          {calls.length > 0 && <McpCallTable calls={calls} />}
          {error && <p className="text-sm text-destructive">{error}</p>}
          {loading ? (
            <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
          ) : next !== null ? (
            <Button variant="outline" onClick={() => load(next)}>
              Load older
            </Button>
          ) : (
            calls.length === 0 &&
            !error && (
              <p className="text-muted-foreground">
                {!filter.username && !filter.tool && !filter.result ? "No tool calls yet." : "No tool calls match these filters."}
              </p>
            )
          )}
        </>
      )}
    </div>
  );
}
