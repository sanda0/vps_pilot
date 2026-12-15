import { FormEvent, useState } from "react";
import { Loader2, Plus } from "lucide-react";
import { apiErrorMessage, notificationsApi } from "@/lib/api";
import { DestinationKind, NotificationDestination } from "@/types/notification";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useToast } from "@/hooks/use-toast";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

const PLACEHOLDER: Record<DestinationKind, string> = {
  email: "ops@example.com",
  discord: "https://discord.com/api/webhooks/…",
  slack: "https://hooks.slack.com/services/…",
};

// One row: kind, address or webhook URL, Add. New destinations start enabled.
export function AddDestinationForm({ onAdded }: { onAdded: (d: NotificationDestination) => void }) {
  const [kind, setKind] = useState<DestinationKind>("email");
  const [target, setTarget] = useState("");
  const [saving, setSaving] = useState(false);
  const { toast } = useToast();

  const submit = async (e: FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      onAdded(await notificationsApi.create(kind, target));
      setTarget("");
    } catch (err) {
      toast({ variant: "destructive", title: "Error", description: apiErrorMessage(err, "Failed to add the destination") });
    } finally {
      setSaving(false);
    }
  };

  return (
    <form onSubmit={submit} className="flex flex-wrap items-center gap-2">
      <Select value={kind} onValueChange={(v) => setKind(v as DestinationKind)}>
        <SelectTrigger className="w-32" aria-label="Kind">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="email">Email</SelectItem>
          <SelectItem value="discord">Discord</SelectItem>
          <SelectItem value="slack">Slack</SelectItem>
        </SelectContent>
      </Select>
      <Input
        value={target}
        onChange={(e) => setTarget(e.target.value)}
        placeholder={PLACEHOLDER[kind]}
        aria-label={kind === "email" ? "Email address" : "Webhook URL"}
        className="flex-1 min-w-64 max-w-xl"
      />
      <Button type="submit" disabled={saving || target.trim() === ""}>
        {saving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
        Add
      </Button>
    </form>
  );
}
