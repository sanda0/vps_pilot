import { useState } from "react";
import { useAtomValue } from "jotai";
import { userAtom } from "@/atoms/user";
import { apiErrorMessage, apiTokensApi } from "@/lib/api";
import { Role, ROLES, roleAllows } from "@/lib/roles";
import { ApiToken } from "@/types/api-token";
import { McpSetup } from "@/components/mcp-setup";
import { RoleSelect } from "@/components/role-select";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

const EXPIRY: [days: string, label: string][] = [
  ["30", "30 days"],
  ["90", "90 days"],
  ["365", "1 year"],
  ["0", "Never"],
];

interface CreateTokenDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated: (token: ApiToken) => void;
}

// Creates an API token, then shows it with setup steps. The hub returns the
// token only once, so that view closes by its button, not by a stray click.
export function CreateTokenDialog({ open, onOpenChange, onCreated }: CreateTokenDialogProps) {
  const me = useAtomValue(userAtom);
  const [name, setName] = useState("");
  const [role, setRole] = useState<Role>("viewer");
  const [days, setDays] = useState("90");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [secret, setSecret] = useState<string | null>(null);

  const close = (next: boolean) => {
    // Closing while the request runs would lose the token it returns.
    if (saving) return;
    if (!next) {
      setName("");
      setRole("viewer");
      setDays("90");
      setError(null);
      setSecret(null);
    }
    onOpenChange(next);
  };

  const save = async () => {
    setSaving(true);
    setError(null);
    try {
      const { token, ...created } = await apiTokensApi.create({ name: name.trim(), role, expires_in_days: Number(days) });
      setSecret(token);
      onCreated(created);
    } catch (err) {
      setError(apiErrorMessage(err, "Failed to create the token"));
    } finally {
      setSaving(false);
    }
  };

  if (secret) {
    return (
      <Dialog open={open} onOpenChange={close}>
        <DialogContent
          className="max-h-dvh overflow-y-auto sm:max-w-[640px]"
          onInteractOutside={(e) => e.preventDefault()}
          onEscapeKeyDown={(e) => e.preventDefault()}
        >
          <DialogHeader>
            <DialogTitle>Connect {name.trim()}</DialogTitle>
            <DialogDescription>
              Copy what you need now: the token won't be shown again. Anyone who has it can use this hub as you.
            </DialogDescription>
          </DialogHeader>
          <McpSetup token={secret} />
          <DialogFooter>
            <Button onClick={() => close(false)}>Done</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    );
  }

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent className="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>Create token</DialogTitle>
          <DialogDescription>
            What tools return, including logs and command output, goes to the assistant and its AI provider.
          </DialogDescription>
        </DialogHeader>
        <form
          className="grid gap-4 py-2"
          onSubmit={(e) => {
            e.preventDefault();
            save();
          }}
        >
          <div className="grid gap-2">
            <Label htmlFor="token-name">Name</Label>
            <Input
              id="token-name"
              value={name}
              maxLength={64}
              placeholder="work laptop"
              onChange={(e) => setName(e.target.value)}
            />
          </div>
          <div className="grid gap-2">
            <Label>Role</Label>
            <RoleSelect value={role} onChange={setRole} roles={ROLES.filter((r) => roleAllows(me?.role, r))} />
            <p className="text-xs text-muted-foreground">
              Viewer tokens only read. Operator and admin tokens can also run commands, start backups and rescan projects.
            </p>
          </div>
          <div className="grid gap-2">
            <Label>Expires after</Label>
            <Select value={days} onValueChange={setDays}>
              <SelectTrigger aria-label="Expires after">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {EXPIRY.map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => close(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={saving || !name.trim()}>
              {saving ? "Creating…" : "Create token"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
