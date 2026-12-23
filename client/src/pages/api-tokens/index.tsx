import { useEffect, useState } from "react";
import { formatDistanceToNow } from "date-fns";
import { Loader2, Plus, Trash2 } from "lucide-react";
import { apiErrorMessage, apiTokensApi } from "@/lib/api";
import { ApiToken } from "@/types/api-token";
import { CreateTokenDialog } from "@/components/create-token-dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { useToast } from "@/hooks/use-toast";
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from "@/components/ui/alert-dialog";
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from "@/components/ui/breadcrumb";

const date = (seconds: number) => new Date(seconds * 1000).toLocaleDateString();

function Expiry({ at }: { at: number | null }) {
  if (at === null) return <>Never</>;
  if (at * 1000 <= Date.now()) return <Badge variant="destructive">Expired</Badge>;
  return <>{date(at)}</>;
}

export default function ApiTokensPage() {
  const [tokens, setTokens] = useState<ApiToken[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [revoking, setRevoking] = useState<ApiToken | null>(null);
  const { toast } = useToast();

  const revoke = async () => {
    if (!revoking) return;
    try {
      await apiTokensApi.remove(revoking.id);
      setTokens((list) => list.filter((x) => x.id !== revoking.id));
      toast({ title: "Token revoked", description: `${revoking.name} no longer works.` });
    } catch (err) {
      toast({ variant: "destructive", title: "Error", description: apiErrorMessage(err, "Failed to revoke the token") });
    } finally {
      setRevoking(null);
    }
  };

  useEffect(() => {
    apiTokensApi
      .list()
      .then(setTokens)
      .catch((err) => setError(apiErrorMessage(err, "Failed to load API tokens")))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div className="flex-1 space-y-6 p-8">
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink href="/">Home</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>API tokens</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div className="flex items-start justify-between gap-4">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">API tokens</h1>
          <p className="text-muted-foreground max-w-2xl">
            Your tokens let an AI assistant such as Claude use this hub over MCP, as you. Use a separate token for each
            machine, so you can revoke one alone.
          </p>
        </div>
        <Button onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4" />
          Create token
        </Button>
      </div>
      <CreateTokenDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={(t) => setTokens((list) => [...list, t])}
      />

      <AlertDialog open={revoking !== null} onOpenChange={(open) => !open && setRevoking(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Revoke {revoking?.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              Anything using this token loses access right away. This can't be undone.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={revoke} className="bg-destructive hover:bg-destructive/90">
              Revoke
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {loading ? (
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      ) : error ? (
        <p className="text-sm text-destructive">{error}</p>
      ) : tokens.length === 0 ? (
        <p className="text-muted-foreground">You have no API tokens yet.</p>
      ) : (
        <div className="rounded-lg border overflow-x-auto">
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-left text-muted-foreground">
              <tr>
                <th className="px-4 py-2 font-medium">Name</th>
                <th className="px-4 py-2 font-medium">Role</th>
                <th className="px-4 py-2 font-medium">Created</th>
                <th className="px-4 py-2 font-medium">Expires</th>
                <th className="px-4 py-2 font-medium">Last used</th>
                <th className="px-4 py-2" />
              </tr>
            </thead>
            <tbody>
              {tokens.map((t) => (
                <tr key={t.id} className="border-t">
                  <td className="min-w-32 px-4 py-2 font-medium break-words">{t.name}</td>
                  <td className="px-4 py-2 capitalize">{t.role}</td>
                  <td className="px-4 py-2 text-muted-foreground">{date(t.created_at)}</td>
                  <td className="px-4 py-2 text-muted-foreground">
                    <Expiry at={t.expires_at} />
                  </td>
                  <td className="px-4 py-2 text-muted-foreground">
                    {t.last_used_at === null
                      ? "Never"
                      : formatDistanceToNow(new Date(t.last_used_at * 1000), { addSuffix: true })}
                  </td>
                  <td className="px-4 py-2 text-right whitespace-nowrap">
                    <Button variant="ghost" size="sm" className="text-destructive" onClick={() => setRevoking(t)}>
                      <Trash2 className="h-4 w-4" />
                      Revoke
                    </Button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
