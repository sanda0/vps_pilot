import { useState } from "react";
import { apiErrorMessage, usersApi } from "@/lib/api";
import { Role } from "@/lib/roles";
import { DashboardUser } from "@/types/user";
import { useToast } from "@/hooks/use-toast";
import { RoleSelect } from "@/components/role-select";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";

interface AddUserDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onAdded: (user: DashboardUser) => void;
}

// Adds a dashboard user. New users start as viewers unless another role is
// picked; the hub checks every field and reports what is wrong.
export function AddUserDialog({ open, onOpenChange, onAdded }: AddUserDialogProps) {
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<Role>("viewer");
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const { toast } = useToast();

  const close = (next: boolean) => {
    if (!next) {
      setUsername("");
      setEmail("");
      setPassword("");
      setRole("viewer");
      setError(null);
    }
    onOpenChange(next);
  };

  const save = async () => {
    setSaving(true);
    setError(null);
    try {
      const user = await usersApi.create({ username: username.trim(), email: email.trim(), password, role });
      toast({ title: "User added", description: `${user.username} can sign in with ${user.email}.` });
      onAdded(user);
      close(false);
    } catch (err) {
      setError(apiErrorMessage(err, "Failed to add the user"));
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={close}>
      <DialogContent className="sm:max-w-[440px]">
        <DialogHeader>
          <DialogTitle>Add user</DialogTitle>
          <DialogDescription>
            Share the password with them yourself; the hub doesn't send email invites.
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
            <Label htmlFor="new-username">Username</Label>
            <Input id="new-username" value={username} onChange={(e) => setUsername(e.target.value)} />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="new-email">Email</Label>
            <Input id="new-email" type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </div>
          <div className="grid gap-2">
            <Label htmlFor="new-password">Password</Label>
            <Input
              id="new-password"
              type="password"
              autoComplete="new-password"
              placeholder="At least 8 characters"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>
          <div className="grid gap-2">
            <Label>Role</Label>
            <RoleSelect value={role} onChange={setRole} />
          </div>
          {error && <p className="text-sm text-destructive">{error}</p>}
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => close(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={saving || !username.trim() || !email.trim() || password.length < 8}>
              {saving ? "Adding…" : "Add user"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
