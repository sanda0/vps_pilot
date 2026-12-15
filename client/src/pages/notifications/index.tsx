import { useEffect, useState } from "react";
import { useAtomValue } from "jotai";
import { Loader2, Send, Trash2, TriangleAlert } from "lucide-react";
import { SocialIcon } from "react-social-icons";
import { userAtom } from "@/atoms/user";
import { AddDestinationForm } from "@/components/add-destination-form";
import { apiErrorMessage, notificationsApi } from "@/lib/api";
import { roleAllows } from "@/lib/roles";
import { NotificationDestination } from "@/types/notification";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { useToast } from "@/hooks/use-toast";
import { AlertDialog, AlertDialogAction, AlertDialogCancel, AlertDialogContent, AlertDialogDescription, AlertDialogFooter, AlertDialogHeader, AlertDialogTitle } from "@/components/ui/alert-dialog";
import { Breadcrumb, BreadcrumbItem, BreadcrumbLink, BreadcrumbList, BreadcrumbPage, BreadcrumbSeparator } from "@/components/ui/breadcrumb";

const KIND_LABEL = { email: "Email", discord: "Discord", slack: "Slack" } as const;

export default function NotificationsPage() {
  const me = useAtomValue(userAtom);
  const isAdmin = roleAllows(me?.role, "admin");
  const [dests, setDests] = useState<NotificationDestination[]>([]);
  const [emailConfigured, setEmailConfigured] = useState(true);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [testing, setTesting] = useState<number | null>(null);
  const [removing, setRemoving] = useState<NotificationDestination | null>(null);
  const { toast } = useToast();

  const failed = (err: unknown, fallback: string) =>
    toast({ variant: "destructive", title: "Error", description: apiErrorMessage(err, fallback) });

  const replace = (d: NotificationDestination) => setDests((list) => list.map((x) => (x.id === d.id ? d : x)));

  const setEnabled = async (d: NotificationDestination, enabled: boolean) => {
    replace({ ...d, enabled });
    try {
      replace(await notificationsApi.setEnabled(d.id, enabled));
    } catch (err) {
      replace(d);
      failed(err, "Failed to change the destination");
    }
  };

  const test = async (d: NotificationDestination) => {
    setTesting(d.id);
    try {
      await notificationsApi.test(d.id);
      toast({ title: "Test sent", description: `Check ${d.target} for a message marked TEST.` });
    } catch (err) {
      failed(err, "The test message wasn't sent");
    } finally {
      setTesting(null);
    }
  };

  const remove = async () => {
    if (!removing) return;
    try {
      await notificationsApi.remove(removing.id);
      setDests((list) => list.filter((x) => x.id !== removing.id));
    } catch (err) {
      failed(err, "Failed to remove the destination");
    } finally {
      setRemoving(null);
    }
  };

  useEffect(() => {
    if (!isAdmin) return;
    notificationsApi
      .list()
      .then((list) => {
        setDests(list.data);
        setEmailConfigured(list.email_configured);
      })
      .catch((err) => setError(apiErrorMessage(err, "Failed to load destinations")))
      .finally(() => setLoading(false));
  }, [isAdmin]);

  const emailBlocked = !emailConfigured && dests.some((d) => d.kind === "email" && d.enabled);

  return (
    <div className="flex-1 space-y-6 p-8">
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink href="/">Home</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage>Notifications</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <div>
        <h1 className="text-3xl font-bold tracking-tight">Notifications</h1>
        <p className="text-muted-foreground max-w-2xl">
          Every alert, on every node, goes to every enabled destination. Alerts themselves decide when to send.
        </p>
      </div>

      <AlertDialog open={removing !== null} onOpenChange={(open) => !open && setRemoving(null)}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Remove this destination?</AlertDialogTitle>
            <AlertDialogDescription>
              Alerts stop going to {removing?.target}. To pause it instead, turn it off.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction onClick={remove} className="bg-destructive hover:bg-destructive/90">
              Remove
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {emailBlocked && (
        <Alert variant="destructive">
          <TriangleAlert className="h-4 w-4" />
          <AlertTitle>Email can't be sent</AlertTitle>
          <AlertDescription>
            Set MAIL_HOST, MAIL_PORT, MAIL_USERNAME, MAIL_PASSWORD and MAIL_FROM_ADDRESS in the hub's env file, then restart the hub.
          </AlertDescription>
        </Alert>
      )}

      {isAdmin && !loading && !error && <AddDestinationForm onAdded={(d) => setDests((list) => [...list, d])} />}

      {!isAdmin ? (
        <p className="text-muted-foreground">Only admins can manage notifications.</p>
      ) : loading ? (
        <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
      ) : error ? (
        <p className="text-sm text-destructive">{error}</p>
      ) : dests.length === 0 ? (
        <p className="text-muted-foreground">No destinations yet: alerts aren't sent anywhere.</p>
      ) : (
        <div className="rounded-lg border overflow-x-auto">
          <table className="w-full text-sm">
            <thead className="bg-muted/50 text-left text-muted-foreground">
              <tr>
                <th className="px-4 py-2 font-medium">Destination</th>
                <th className="px-4 py-2 font-medium">Enabled</th>
                <th className="px-4 py-2" />
              </tr>
            </thead>
            <tbody>
              {dests.map((d) => (
                <tr key={d.id} className="border-t">
                  <td className="px-4 py-2">
                    <div className="flex items-center gap-3">
                      <SocialIcon network={d.kind} style={{ height: 28, width: 28 }} as="span" />
                      <div className="min-w-0">
                        <div className="font-medium">{KIND_LABEL[d.kind]}</div>
                        <div className="max-w-md truncate font-mono text-xs text-muted-foreground" title={d.target}>
                          {d.target}
                        </div>
                      </div>
                    </div>
                  </td>
                  <td className="px-4 py-2">
                    <Switch checked={d.enabled} onCheckedChange={(v) => setEnabled(d, v)} aria-label="Enabled" />
                  </td>
                  <td className="px-4 py-2 text-right whitespace-nowrap">
                    <Button variant="ghost" size="sm" onClick={() => test(d)} disabled={testing === d.id}>
                      {testing === d.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <Send className="h-4 w-4" />}
                      Send test
                    </Button>
                    <Button variant="ghost" size="sm" className="text-destructive" onClick={() => setRemoving(d)}>
                      <Trash2 className="h-4 w-4" />
                      Remove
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
