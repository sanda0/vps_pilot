import { useCallback, useEffect, useMemo, useState } from "react";
import { useParams } from "react-router";
import { formatDistanceToNowStrict } from "date-fns";
import { Star } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useCan } from "@/hooks/use-role";
import { useToast } from "@/hooks/use-toast";
import { apiErrorMessage, servicesApi } from "@/lib/api";
import { cn, formatBytes } from "@/lib/utils";
import { NodeService, NodeServices } from "@/types/service";

// The agent sends a snapshot every 30 s, and sooner when a service changes
// state.
const POLL_MS = 15_000;

type Filter = "all" | "running" | "failed" | "starred";

const filters: { value: Filter; label: string }[] = [
  { value: "all", label: "All" },
  { value: "running", label: "Running" },
  { value: "failed", label: "Failed" },
  { value: "starred", label: "Starred" },
];

function isFailed(s: NodeService) {
  return s.active_state === "failed" || !s.present;
}

function matches(s: NodeService, filter: Filter, search: string) {
  if (filter === "running" && s.active_state !== "active") return false;
  if (filter === "failed" && !isFailed(s)) return false;
  if (filter === "starred" && !s.starred) return false;
  const q = search.trim().toLowerCase();
  return !q || s.name.toLowerCase().includes(q) || s.description.toLowerCase().includes(q);
}

function StateBadge({ service }: { service: NodeService }) {
  if (!service.present) return <Badge variant="destructive">Not found</Badge>;
  const label = service.sub_state || service.active_state;
  if (service.active_state === "failed") return <Badge variant="destructive">{label}</Badge>;
  if (service.active_state === "active") return <Badge variant="outline">{label}</Badge>;
  return <Badge variant="secondary">{label}</Badge>;
}

// How long the service has been running, or when it stopped or failed.
function Since({ service }: { service: NodeService }) {
  if (!service.since || !service.present) return <>—</>;
  const d = formatDistanceToNowStrict(new Date(service.since * 1000));
  if (service.active_state === "active") return <>up {d}</>;
  if (service.active_state === "failed") return <>failed {d} ago</>;
  if (service.active_state === "inactive") return <>stopped {d} ago</>;
  return <>{d} ago</>;
}

function StarButton({ service, onToggle }: { service: NodeService; onToggle: () => void }) {
  const label = service.starred ? `Unstar ${service.name}` : `Star ${service.name}`;
  return (
    <button
      type="button"
      onClick={onToggle}
      title={service.starred ? "Starred: alerts when it fails or keeps restarting" : "Star to get alerts"}
      aria-label={label}
      aria-pressed={service.starred}
      className="text-muted-foreground hover:text-foreground"
    >
      <Star className={cn("h-4 w-4", service.starred && "fill-current text-foreground")} />
    </button>
  );
}

function Notice({ services }: { services: NodeServices }) {
  if (services.supported === false) {
    return (
      <p className="text-sm text-muted-foreground">
        This node's agent doesn't report services. It needs agent v0.8.0 or later, running on a server with
        systemd.
      </p>
    );
  }
  if (!services.online) {
    return (
      <p className="text-sm text-muted-foreground">
        The node is offline. Services are shown as its agent last reported them.
      </p>
    );
  }
  return null;
}

// A node's systemd services as its agent reports them. Read-only: start or
// stop a service with a command declared in config.vpspilot.json.
export default function ServicesTab() {
  const { id } = useParams<{ id: string }>();
  const [services, setServices] = useState<NodeServices | null>(null);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState<Filter>("all");
  const [search, setSearch] = useState("");
  const canStar = useCan("operator");
  const { toast } = useToast();

  const load = useCallback(async () => {
    try {
      setServices(await servicesApi.list(Number(id)));
      setError("");
    } catch (err) {
      setError(apiErrorMessage(err, "Couldn't load the services"));
    }
  }, [id]);

  useEffect(() => {
    load();
    const timer = setInterval(load, POLL_MS);
    return () => clearInterval(timer);
  }, [load]);

  const toggleStar = async (service: NodeService) => {
    const starred = !service.starred;
    const update = (value: boolean) =>
      setServices((prev) =>
        prev && { ...prev, data: prev.data.map((s) => (s.name === service.name ? { ...s, starred: value } : s)) },
      );
    update(starred);
    try {
      await servicesApi.star(Number(id), service.name, starred);
    } catch (err) {
      update(!starred);
      toast({
        title: "Couldn't change the star",
        description: apiErrorMessage(err, "Try again"),
        variant: "destructive",
      });
    }
  };

  const shown = useMemo(
    () =>
      (services?.data ?? [])
        .filter((s) => matches(s, filter, search))
        .sort((a, b) => a.name.localeCompare(b.name, undefined, { sensitivity: "base" })),
    [services, filter, search],
  );
  const failed = services?.data.filter(isFailed).length ?? 0;

  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-3">
        <div className="text-2xl font-semibold">Services</div>
        <div className="flex gap-1">
          {filters.map((f) => (
            <Button
              key={f.value}
              size="sm"
              variant={filter === f.value ? "default" : "outline"}
              onClick={() => setFilter(f.value)}
            >
              {f.label}
              {f.value === "failed" && failed > 0 && ` (${failed})`}
            </Button>
          ))}
        </div>
        <Input
          className="ml-auto h-8 w-56"
          placeholder="Search services"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
        />
      </div>
      {error && <p className="text-sm text-destructive">{error}</p>}
      {services && <Notice services={services} />}
      {services === null && !error && <p className="text-sm text-muted-foreground">Loading…</p>}
      {services && services.data.length > 0 && (
        <div className="overflow-x-auto border">
          <table className="w-full text-sm">
            <thead className="border-b bg-muted/50 text-left text-xs text-muted-foreground">
              <tr>
                <th className="w-8 px-3 py-2" aria-label="Starred" />
                <th className="px-3 py-2 font-medium">Service</th>
                <th className="px-3 py-2 font-medium">State</th>
                <th className="px-3 py-2 font-medium">Since</th>
                <th className="px-3 py-2 text-right font-medium">Restarts</th>
                <th className="px-3 py-2 text-right font-medium">Memory</th>
                <th className="px-3 py-2 text-right font-medium">CPU</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {shown.map((s) => (
                <tr key={s.name} className={cn(isFailed(s) && "bg-destructive/5")}>
                  <td className="px-3 py-2">
                    {canStar ? (
                      <StarButton service={s} onToggle={() => toggleStar(s)} />
                    ) : (
                      s.starred && <Star className="h-4 w-4 fill-current" aria-label="Starred" />
                    )}
                  </td>
                  <td className="px-3 py-2">
                    <div className="font-medium">{s.name}</div>
                    {s.description && <div className="text-xs text-muted-foreground">{s.description}</div>}
                  </td>
                  <td className="px-3 py-2">
                    <StateBadge service={s} />
                  </td>
                  <td className="whitespace-nowrap px-3 py-2 text-muted-foreground">
                    <Since service={s} />
                  </td>
                  <td className="px-3 py-2 text-right tabular-nums">{s.restarts}</td>
                  <td className="whitespace-nowrap px-3 py-2 text-right tabular-nums">
                    {s.memory === null ? "—" : formatBytes(s.memory)}
                  </td>
                  <td className="px-3 py-2 text-right tabular-nums">
                    {s.cpu_percent === null ? "—" : `${s.cpu_percent.toFixed(1)}%`}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {shown.length === 0 && <p className="px-3 py-4 text-sm text-muted-foreground">No services match.</p>}
        </div>
      )}
    </div>
  );
}
